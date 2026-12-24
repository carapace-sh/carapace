//go:build unix

package state

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/carapace-sh/carapace/internal/env"
)

// stateDirPath creates the expected <runtime>/<Scope>/<uid>/<pid>
// layout and returns the pid directory; missing specifies an absent
// pid directory within an otherwise valid layout.
func stateDirPath(t *testing.T, missing bool) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "carapace", "state", "12345", "4321")
	if missing {
		return dir
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestStateValue(t *testing.T) {
	dir := stateDirPath(t, false)
	if err := os.WriteFile(filepath.Join(dir, "hashdirs"), []byte("code=/home/user/code\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	if got := Value("hashdirs"); got != "code=/home/user/code\n" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueEnvAbsent(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_DIR, "")
	if got := Value("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueRelativePath(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_DIR, "relative/path")
	if got := Value("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueLayoutMismatch(t *testing.T) {
	dir := t.TempDir() // outside the carapace/state scope
	if err := os.WriteFile(filepath.Join(dir, "hashdirs"), []byte("code=/home/user/code\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	if got := Value("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueScopeSymlink(t *testing.T) {
	root := t.TempDir()
	foreign := filepath.Join(root, "foreign", "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(foreign, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(foreign, "hashdirs"), []byte("code=/home/user/code\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "foreign", "carapace"), filepath.Join(root, "carapace")); err != nil {
		t.Skip(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(root, "carapace", "state", "12345", "4321"))

	if got := Value("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueLeafSymlink(t *testing.T) {
	// a symlinked per-pid directory would be resolved by os.OpenRoot,
	// redirecting reads into attacker-chosen content
	root := t.TempDir()
	leaf := filepath.Join(root, "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(filepath.Dir(leaf), 0o700); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(t.TempDir(), "foreign")
	if err := os.Mkdir(foreign, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(foreign, "hashdirs"), []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(foreign, leaf); err != nil {
		t.Skip(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, leaf)

	if got := Value("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueMissingFile(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_DIR, stateDirPath(t, true))
	if got := Value("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueTraversal(t *testing.T) {
	dir := stateDirPath(t, false)
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "hashdirs"), []byte("code=/home/user/code\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	for _, name := range []string{"..", "../x", "sub/hashdirs", "/etc/passwd", "."} {
		if got := Value(name); got != "" {
			t.Errorf("Value(%q) = %q, want empty", name, got)
		}
	}
}

func TestStateValueSymlink(t *testing.T) {
	dir := stateDirPath(t, false)
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "hashdirs")); err != nil {
		t.Skip(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	if got := Value("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueSizeCap(t *testing.T) {
	t.Run("mid-line", func(t *testing.T) {
		dir := stateDirPath(t, false)
		content := strings.Repeat("value\n", maxStateBytes/6+1)
		if err := os.WriteFile(filepath.Join(dir, "hashdirs"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv(env.CARAPACE_STATE_DIR, dir)

		want := strings.Repeat("value\n", maxStateBytes/6) // the truncated final line is dropped
		if got := Value("hashdirs"); got != want {
			t.Fatalf("got %v bytes, want %v", len(got), len(want))
		}
	})

	t.Run("no-newline", func(t *testing.T) {
		dir := stateDirPath(t, false)
		content := strings.Repeat("a", maxStateBytes+1)
		if err := os.WriteFile(filepath.Join(dir, "hashdirs"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv(env.CARAPACE_STATE_DIR, dir)

		if got := Value("hashdirs"); got != "" {
			t.Fatalf("got %v bytes", len(got))
		}
	})
}

func TestStateValueDirectory(t *testing.T) {
	dir := stateDirPath(t, false)
	if err := os.Mkdir(filepath.Join(dir, "hashdirs"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	if got := Value("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueSizeCapBoundary(t *testing.T) {
	dir := stateDirPath(t, false)
	content := strings.Repeat("a", maxStateBytes)
	if err := os.WriteFile(filepath.Join(dir, "hashdirs"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	if got := Value("hashdirs"); got != content {
		t.Fatalf("got %v bytes", len(got))
	}
}

// stateRoot creates the expected <runtime>/<Scope>/<uid> layout and
// returns the uid directory holding the per-pid state directories.
func stateRoot(t *testing.T) string {
	t.Helper()
	t.Setenv(env.CARAPACE_STATE_UID, "12345")
	uid := filepath.Join(t.TempDir(), "carapace", "state", "12345")
	if err := os.MkdirAll(uid, 0o700); err != nil {
		t.Fatal(err)
	}
	return uid
}

func TestMatchesLayout(t *testing.T) {
	base := t.TempDir()
	for _, tc := range []struct {
		path string
		ok   bool
	}{
		{filepath.Join(base, "carapace", "state", "12345", "4321"), true},
		{filepath.Join(base, "carapace", "state", "12345", "4321") + "/", true},
		{filepath.Join(base, "carapace", "state", "12345"), false},
		{filepath.Join(base, "carapace", "state", "12345", "abc"), false},
		{filepath.Join(base, "carapace", "state", "12345", "+5"), false},
		{filepath.Join(base, "carapace", "state", "12345", "-5"), false},
		{filepath.Join(base, "carapace", "state", "12x45", "4321"), false},
		{filepath.Join(base, "other", "state", "12345", "4321"), false},
		{filepath.Join(base, "carapace", "other", "12345", "4321"), false},
	} {
		if got := matchesLayout(tc.path); got != tc.ok {
			t.Errorf("matchesLayout(%v) = %v, want %v", tc.path, got, tc.ok)
		}
	}
}

func TestPruneStateDirs(t *testing.T) {
	uid := stateRoot(t)
	old := time.Now().Add(-2 * stateTTL)
	setOld := func(path string) {
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	makeDir := func(name string) string {
		path := filepath.Join(uid, name)
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}

	own := makeDir("34567") // own directory is never pruned
	setOld(own)
	staleFile := makeDir("12345") // oldest state file beyond TTL: pruned
	if err := os.WriteFile(filepath.Join(staleFile, "hashdirs"), []byte("a=/b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	setOld(staleFile)
	setOld(filepath.Join(staleFile, "hashdirs"))
	freshFile := makeDir("23456") // recent state file: kept despite old directory
	if err := os.WriteFile(filepath.Join(freshFile, "hashdirs"), []byte("a=/b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	setOld(freshFile)
	staleEmpty := makeDir("45678") // no state file at all beyond TTL: pruned
	setOld(staleEmpty)
	freshEmpty := makeDir("56789")   // recently touched: kept
	nonNumeric := makeDir("garbage") // unexpected content: never touched
	setOld(nonNumeric)

	entries, err := os.ReadDir(uid)
	if err != nil {
		t.Fatal(err)
	}
	pruneStateDirs(filepath.Join(uid, "34567"), entries)

	if _, err := os.Stat(staleFile); !os.IsNotExist(err) {
		t.Errorf("stale directory not removed: %v", err)
	}
	if _, err := os.Stat(staleEmpty); !os.IsNotExist(err) {
		t.Errorf("stale empty directory not removed: %v", err)
	}
	for _, keep := range []string{own, freshFile, freshEmpty, nonNumeric} {
		if _, err := os.Stat(keep); err != nil {
			t.Errorf("directory removed unexpectedly: %v: %v", keep, err)
		}
	}
}

func TestPruneGuards(t *testing.T) {
	uid := stateRoot(t)
	stale := make([]string, 0, pruneThreshold+1)
	old := time.Now().Add(-2 * stateTTL)
	for i := range pruneThreshold + 1 { // all stale, above the threshold
		path := filepath.Join(uid, strconv.Itoa(10000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		stale = append(stale, path)
	}

	for _, dir := range []string{"", "relative/path", filepath.Join(uid, "missing", "99999")} {
		t.Run(dir, func(t *testing.T) {
			t.Setenv(env.CARAPACE_STATE_DIR, dir)
			Prune()

			for _, path := range stale {
				if _, err := os.Stat(path); err != nil {
					t.Errorf("directory removed unexpectedly: %v: %v", path, err)
				}
			}
		})
	}
}

func TestPruneThresholdBoundary(t *testing.T) {
	uid := stateRoot(t)
	stale := make([]string, 0, pruneThreshold)
	old := time.Now().Add(-2 * stateTTL)
	for i := range pruneThreshold { // exactly the threshold: no prune
		path := filepath.Join(uid, strconv.Itoa(10000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		stale = append(stale, path)
	}

	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(uid, "99999"))
	Prune()

	for _, path := range stale {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("directory removed unexpectedly: %v: %v", path, err)
		}
	}
}

func TestPrune(t *testing.T) {
	uid := stateRoot(t)
	stale := make([]string, 0, pruneThreshold+1)
	for i := range pruneThreshold + 1 {
		path := filepath.Join(uid, strconv.Itoa(10000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if i < pruneThreshold { // the own directory stays fresh within the threshold
			continue
		}
		old := time.Now().Add(-2 * stateTTL)
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		stale = append(stale, path)
	}

	if err := os.Mkdir(filepath.Join(uid, "99999"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(uid, "99999"))
	Prune()

	if _, err := os.Stat(stale[0]); !os.IsNotExist(err) {
		t.Errorf("stale directory not removed: %v", err)
	}
}

func TestPruneScopeSymlink(t *testing.T) {
	root := t.TempDir()
	foreign := filepath.Join(root, "foreign", "carapace", "state", "12345")
	if err := os.MkdirAll(foreign, 0o700); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * stateTTL)
	stale := make([]string, 0, pruneThreshold+1)
	for i := range pruneThreshold + 1 {
		path := filepath.Join(foreign, strconv.Itoa(10000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		stale = append(stale, path)
	}
	if err := os.Symlink(filepath.Join(root, "foreign", "carapace"), filepath.Join(root, "carapace")); err != nil {
		t.Skip(err)
	}

	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(root, "carapace", "state", "12345", "99999"))
	Prune()

	for _, path := range stale {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("directory removed unexpectedly: %v: %v", path, err)
		}
	}
}

func TestPruneLayoutMismatch(t *testing.T) {
	uid := t.TempDir() // missing the carapace/state scope directories
	stale := make([]string, 0, pruneThreshold+1)
	old := time.Now().Add(-2 * stateTTL)
	for i := range pruneThreshold + 1 {
		path := filepath.Join(uid, strconv.Itoa(10000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		stale = append(stale, path)
	}

	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(uid, "99999"))
	Prune()

	for _, path := range stale {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("directory removed unexpectedly: %v: %v", path, err)
		}
	}
}

func TestPruneForeignContent(t *testing.T) {
	uid := stateRoot(t)
	old := time.Now().Add(-2 * stateTTL)
	stale := func(name string, entries map[string]string) string {
		path := filepath.Join(uid, name)
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		for name, content := range entries {
			file := filepath.Join(path, name)
			if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(file, old, old); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		return path
	}

	stateFile := stale("23456", map[string]string{"hashdirs": "a=/b\n"})                             // state files only: pruned
	oversized := stale("23457", map[string]string{"hashdirs": strings.Repeat("a", maxStateBytes+1)}) // oversized capture: pruned
	setOld := func(path string) {
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	setOld(filepath.Join(oversized, "hashdirs"))

	nested := func(name, sub string) string {
		path := filepath.Join(uid, name, sub)
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(uid, name)
		if err := os.Chtimes(dir, old, old); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	subdir := nested("23458", "subdir")

	for i := range pruneThreshold { // pad up to the prune threshold
		path := filepath.Join(uid, strconv.Itoa(100000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Mkdir(filepath.Join(uid, "99999"), 0o700); err != nil {
		t.Fatal(err)
	}

	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(uid, "99999"))
	Prune()

	if _, err := os.Stat(stateFile); !os.IsNotExist(err) {
		t.Errorf("stale directory not removed: %v", err)
	}
	if _, err := os.Stat(oversized); !os.IsNotExist(err) {
		t.Errorf("oversized capture not removed (file sizes must be ignored): %v", err)
	}
	for _, keep := range []string{subdir} {
		if _, err := os.Stat(keep); err != nil {
			t.Errorf("directory removed unexpectedly: %v: %v", keep, err)
		}
	}
}

func TestPruneForeignOwned(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("requires chown privileges")
	}
	uid := stateRoot(t)
	foreign := filepath.Join(uid, "23456")
	if err := os.Mkdir(foreign, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(foreign, "hashdirs"), []byte("a=/b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * stateTTL)
	if err := os.Chtimes(foreign, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(foreign, 1, 1); err != nil {
		t.Skipf("chown failed: %v", err)
	}

	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(uid, "99999"))
	Prune()

	if _, err := os.Stat(foreign); err != nil {
		t.Errorf("foreign-owned directory removed unexpectedly: %v", err)
	}
}

func TestPruneForeignOwnedScope(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("requires chown privileges")
	}
	root := t.TempDir()
	uid := filepath.Join(root, "carapace", "state", "12345")
	if err := os.MkdirAll(uid, 0o700); err != nil {
		t.Fatal(err)
	}
	stale := make([]string, 0, pruneThreshold+1)
	old := time.Now().Add(-2 * stateTTL)
	for i := range pruneThreshold + 1 {
		path := filepath.Join(uid, strconv.Itoa(10000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		stale = append(stale, path)
	}
	if err := os.Chown(uid, 1, 1); err != nil {
		t.Skipf("chown failed: %v", err)
	}

	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(uid, "99999"))
	Prune()

	for _, path := range stale {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("directory removed unexpectedly: %v: %v", path, err)
		}
	}
}

func TestPruneSymlinkedEntry(t *testing.T) {
	uid := stateRoot(t)
	symlinked := filepath.Join(uid, "23456")
	if err := os.Mkdir(symlinked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(symlinked, "hashdirs"), []byte("a=/b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("a=/b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(symlinked, "aliases")); err != nil {
		t.Skip(err)
	}
	old := time.Now().Add(-2 * stateTTL)
	if err := os.Chtimes(symlinked, old, old); err != nil {
		t.Fatal(err)
	}

	t.Setenv(env.CARAPACE_STATE_DIR, filepath.Join(uid, "99999"))
	Prune()

	if _, err := os.Stat(symlinked); err != nil {
		t.Errorf("directory with symlinked entry removed unexpectedly: %v", err)
	}
}
