// Package state provides access to the state directory
// provided by the calling shell through CARAPACE_STATE_DIR.
//
// The state directory travels through the environment and must therefore
// be treated as untrusted; the threat model, the guards in this package
// and the shell snippets, and the residual risks are documented in
// skills/carapace-dev/references/state.md.
package state

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/carapace-sh/carapace/internal/env"
)

// maxStateBytes caps the content of a state file read by Value;
// Prune ignores file sizes, so an oversized capture is still removed.
const maxStateBytes = 1 << 20 // 1 MiB

// stateTTL is how long a state directory may go without a completion before
// it is pruned. As the calling shell rewrites the state files on every
// completion, this is a liveness signal rather than a freshness guarantee;
// a shell that loses its directory simply recreates it on the next
// completion, so the value can be short.
const stateTTL = 15 * time.Minute

// pruneThreshold is the number of sibling state directories above which a
// prune is started, so healthy systems never pay for it.
const pruneThreshold = 16

// pruneWaitTimeout bounds how long AwaitPrune waits for the prune scan,
// so that a pathological scan cannot stall the completion process; a
// scan that hits the timeout is abandoned and retried by the next
// completion.
const pruneWaitTimeout = 10 * time.Millisecond

// pruneDone is closed by Prune when the scan finished. It is created
// eagerly so that AwaitPrune can never miss a scan whose goroutine has
// not been scheduled yet. Processes usually run a single completion, so
// the channel closes once; repeated completions within one process
// (bridges, embedded usage) keep best-effort joins after the first.
// Prune and AwaitPrune are called from the single-threaded completion
// path, so the channel needs no further synchronization.
var pruneDone = make(chan struct{})
var pruneClose sync.Once

// Prune removes state directories of shells that stopped updating them
// within the TTL. It does nothing unless more sibling state directories
// than the threshold exist within the same user scope, so healthy
// systems never scan for them. As the directory is provided through the
// environment and could therefore point anywhere, it is first verified
// to follow the expected <runtime>/<Scope>/<uid>/<pid> layout with real
// scope components.
//
// The scan runs in the goroutine spawned by the completion (`go
// state.Prune()`), so it does not extend the completion; AwaitPrune
// awaits it afterwards so that the removal is deterministic.
func Prune() {
	defer pruneClose.Do(func() { close(pruneDone) })
	prune()
}

// AwaitPrune waits for the prune scan, bounded by pruneWaitTimeout, so
// that stale directories are removed deterministically. It is called
// after the completion output was written: the scan usually finishes
// within a millisecond while the shell renders the already-delivered
// candidates, and the timeout only bounds a pathological scan.
func AwaitPrune() {
	select {
	case <-pruneDone:
	case <-time.After(pruneWaitTimeout):
	}
}

// prune runs the scan synchronously, without the channel of Prune, for
// tests and benchmarks that call it repeatedly within one process.
func prune() {
	dir := os.Getenv(env.CARAPACE_STATE_DIR)
	if dir == "" || !filepath.IsAbs(dir) || !matchesLayout(dir) || !scopeReal(dir) {
		return
	}
	entries, err := os.ReadDir(filepath.Dir(filepath.Clean(dir)))
	if err != nil || len(entries) <= pruneThreshold {
		return
	}
	pruneStateDirs(filepath.Clean(dir), entries)
}

// isNumeric reports whether the name consists of digits only, as the
// per-pid directories of the companion snippets do; unlike strconv.Atoi
// it rejects forms like "+5".
func isNumeric(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// matchesLayout reports whether the directory follows the
// <runtime>/<Scope>/<uid>/<pid> layout of the companion snippets, so
// that pruning is confined to directories created for this purpose
// even when the environment variable points elsewhere.
func matchesLayout(dir string) bool {
	clean := filepath.Clean(dir)
	if !isNumeric(filepath.Base(clean)) {
		return false
	}
	uid := filepath.Dir(clean)
	if !isNumeric(filepath.Base(uid)) {
		return false
	}
	scope := strings.Split(Scope, "/")
	state := filepath.Dir(uid)
	return filepath.Base(state) == scope[len(scope)-1] &&
		filepath.Base(filepath.Dir(state)) == scope[0]
}

// scopeReal reports whether the scope components of the layout are
// real directories, with the per-user scope owned by the current user,
// so that a planted or symlinked path cannot redirect reads or pruning
// into foreign data. This includes the leaf itself: a symlinked
// per-pid directory is rejected, as os.OpenRoot would resolve it.
func scopeReal(dir string) bool {
	clean := filepath.Clean(dir)
	info, err := os.Lstat(clean)
	if err != nil || !info.IsDir() {
		return false
	}
	uidDir := filepath.Dir(clean)
	info, err = os.Lstat(uidDir)
	if err != nil || !info.IsDir() || !ownedByCurrentUser(uidDir) {
		return false
	}
	for _, path := range []string{filepath.Dir(uidDir), filepath.Dir(filepath.Dir(uidDir))} {
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			return false
		}
	}
	return true
}

// uidScope reports whether the uid component of the path is the
// invoking user's per-user scope (Uid honors CARAPACE_STATE_UID for
// tests), so pruning never acts on a foreign scope.
func uidScope(path string) bool {
	uid := Uid()
	return uid != "" && filepath.Base(filepath.Dir(filepath.Clean(path))) == uid
}

// pruneStateDirs removes per-pid state directories whose newest state file is
// older than the TTL. Only numeric directories owned by the current user and
// containing only state files are considered, so unexpected content in the
// parent directory is left alone.
func pruneStateDirs(dir string, entries []os.DirEntry) {
	base := filepath.Base(dir)
	parent := filepath.Dir(dir)

	for _, entry := range entries {
		if !isNumeric(entry.Name()) || !entry.IsDir() || entry.Name() == base {
			continue
		}
		path := filepath.Join(parent, entry.Name())
		// verified immediately before the removal: the full scope
		// layout including the carapace and state components, the
		// invoking user's scope and the ownership of the candidate
		if !matchesLayout(path) || !uidScope(path) || !ownedByCurrentUser(path) {
			continue
		}
		if stale, err := stateDirStale(path); err == nil && stale && matchesStateFiles(path) {
			_ = os.RemoveAll(path)
		}
	}
}

// matchesStateFiles reports whether the directory content matches the state
// file pattern: only regular files, as written by the companion snippets.
// Anything else marks the directory as not ours, so that a tampered
// environment variable cannot cause unrelated data to be removed. File
// sizes are ignored, so an oversized capture is still pruned.
func matchesStateFiles(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
	}
	return true
}

// stateDirStale reports whether the newest file within the directory is
// older than the TTL. The directory itself is the fallback when empty, as
// overwriting a file does not update the directory modification time.
func stateDirStale(path string) (bool, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false, err
	}

	var newest time.Time
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(newest) {
			newest = info.ModTime()
		}
	}
	if newest.IsZero() {
		info, err := os.Stat(path)
		if err != nil {
			return false, err
		}
		newest = info.ModTime()
	}
	return time.Since(newest) > stateTTL, nil
}

// Value returns the content of a state file from the directory
// provided by the calling shell through CARAPACE_STATE_DIR.
// As the environment value is untrusted, it is first verified to follow
// the expected <runtime>/<Scope>/<uid>/<pid> layout with real scope
// components; only absolute paths pointing to a regular file are used,
// so that a tampered value cannot cause arbitrary file reads. Content
// is truncated at maxStateBytes; when the truncation cuts mid-line, the
// partial final line is dropped.
func Value(name string) string {
	dir := os.Getenv(env.CARAPACE_STATE_DIR)
	if dir == "" || !filepath.IsAbs(dir) || !matchesLayout(dir) || !scopeReal(dir) {
		return ""
	}
	// state files are plain leaves of the per-pid directory: refuse
	// anything with a separator; parent references are rejected by
	// os.OpenRoot.
	if name == "" || strings.ContainsAny(name, "/\\") {
		return ""
	}

	root, err := os.OpenRoot(filepath.Clean(dir))
	if err != nil {
		return ""
	}
	defer func() { _ = root.Close() }()

	f, err := root.Open(name)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}

	content, err := io.ReadAll(io.LimitReader(f, maxStateBytes+1))
	if err != nil {
		return ""
	}
	if len(content) > maxStateBytes {
		// the file is larger than the cap: a truncated final line is
		// dropped, as a partial token is not a valid state value
		content = content[:maxStateBytes]
		if index := bytes.LastIndexByte(content, '\n'); index >= 0 {
			content = content[:index+1] // keep the complete lines including their newlines
		} else {
			content = nil
		}
	}
	return string(content)
}
