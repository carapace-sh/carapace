package env

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
