package env

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestStateValue(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hashdirs"), []byte("code=/home/user/code\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(CARAPACE_SHELL_STATE, dir)

	if got := stateValue("hashdirs"); got != "code=/home/user/code\n" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueEnvAbsent(t *testing.T) {
	t.Setenv(CARAPACE_SHELL_STATE, "")
	if got := stateValue("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueRelativePath(t *testing.T) {
	t.Setenv(CARAPACE_SHELL_STATE, "relative/path")
	if got := stateValue("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueMissingFile(t *testing.T) {
	t.Setenv(CARAPACE_SHELL_STATE, t.TempDir())
	if got := stateValue("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "hashdirs")); err != nil {
		t.Skip(err)
	}
	t.Setenv(CARAPACE_SHELL_STATE, dir)

	if got := stateValue("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestStateValueSizeCap(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hashdirs"), []byte(strings.Repeat("a", maxStateBytes+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(CARAPACE_SHELL_STATE, dir)

	if got := stateValue("hashdirs"); got != "" {
		t.Fatalf("got %v", got)
	}
}

func TestPruneStateDirs(t *testing.T) {
	uid := t.TempDir()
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

	pruneStateDirs(filepath.Join(uid, "34567"))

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

func TestStartStatePrune(t *testing.T) {
	uid := t.TempDir()
	stale := make([]string, 0, pruneThreshold+1)
	for i := 0; i < pruneThreshold+1; i++ {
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

	t.Setenv(CARAPACE_SHELL_STATE, filepath.Join(uid, "99999"))
	StartStatePrune()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(stale[0]); os.IsNotExist(err) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := os.Stat(stale[0]); !os.IsNotExist(err) {
		t.Errorf("stale directory not removed: %v", err)
	}
}
