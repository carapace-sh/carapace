// Package state provides access to the state directory
// provided by the calling shell through CARAPACE_SHELL_STATE.
package state

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/carapace-sh/carapace/internal/env"
)

const maxStateBytes = 1 << 20 // 1 MiB per state file

// stateTTL is how long a state directory may go without new state before it
// is pruned. A shell that loses its directory simply recreates it on the
// next completion, so the value can be conservative.
const stateTTL = time.Hour

// pruneThreshold is the number of sibling state directories above which a
// prune is started, so healthy systems never pay for it.
const pruneThreshold = 16

// Prune removes state directories of shells that stopped updating
// them within the TTL. It does nothing unless more sibling state
// directories than the threshold exist within the same user scope.
func Prune() {
	dir := os.Getenv(env.CARAPACE_SHELL_STATE)
	if dir == "" || !filepath.IsAbs(dir) {
		return
	}
	if entries, err := os.ReadDir(filepath.Dir(filepath.Clean(dir))); err != nil || len(entries) <= pruneThreshold {
		return
	}
	pruneStateDirs(dir)
}

// pruneStateDirs removes per-pid state directories whose newest state file is
// older than the TTL. Only numeric directories owned by the current user are
// considered, so unexpected content in the parent directory is left alone.
func pruneStateDirs(dir string) {
	base := filepath.Base(filepath.Clean(dir))
	parent := filepath.Dir(filepath.Clean(dir))
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if _, err := strconv.Atoi(entry.Name()); err != nil || !entry.IsDir() || entry.Name() == base {
			continue
		}
		info, err := entry.Info()
		if err != nil || !ownedByCurrentUser(info) {
			continue
		}
		path := filepath.Join(parent, entry.Name())
		if stale, err := stateDirStale(path); err == nil && stale {
			_ = os.RemoveAll(path)
		}
	}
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

// ownedByCurrentUser reports whether the file belongs to the current user.
// As state directories only exist on unix, other platforms are skipped.
func ownedByCurrentUser(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	return stat.Uid == uint32(os.Getuid())
}

// Value returns the content of a state file from the directory
// provided by the calling shell through CARAPACE_SHELL_STATE.
// Only absolute paths pointing to a regular file below the size cap are used,
// so that a tampered value cannot cause arbitrary file reads.
func Value(name string) string {
	dir := os.Getenv(env.CARAPACE_SHELL_STATE)
	if dir == "" || !filepath.IsAbs(dir) {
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
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxStateBytes {
		return ""
	}

	content, err := io.ReadAll(io.LimitReader(f, maxStateBytes))
	if err != nil {
		return ""
	}
	return string(content)
}
