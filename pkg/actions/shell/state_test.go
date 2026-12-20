//go:build unix

package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace/internal/env"
)

func TestReadShellKeyStateDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "functions"), []byte("foo\n_bar\n\nbaz\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	got := readShellKey("functions")
	want := []string{"foo", "_bar", "baz"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestReadShellKeyNoStateDir(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_DIR, "")

	if got := readShellKey("builtins"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestReadShellKeyInvalidStateDir(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_DIR, "relative/path")

	if got := readShellKey("aliases"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestReadShellKeyMissingFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	if got := readShellKey("jobs"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestReadShellKeyRejectsSymlink(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "functions")); err != nil {
		t.Skip(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	if got := readShellKey("functions"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestReadShellKeySizeLimit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "functions"), []byte(strings.Repeat("a\n", maxStateLines+10)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	got := readShellKey("functions")
	if len(got) != maxStateLines {
		t.Fatalf("got %d want %d", len(got), maxStateLines)
	}
}

func TestActionBuiltinsFilters(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "builtins"), []byte(".\n:\n[\necho\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.CARAPACE_STATE_DIR, dir)

	for _, shell := range []string{"bash", "bash-ble", "oil"} { // POSIX compgen builtins share the filter
		t.Run(shell, func(t *testing.T) {
			t.Setenv(env.CARAPACE_SHELL, shell)
			_, vals := common.FromInvokedAction(ActionBuiltins().Invoke(carapace.NewContext("")))
			if len(vals) != 1 || vals[0].Value != "echo" {
				t.Errorf("got %v", vals)
			}
		})
	}

	t.Run("unset", func(t *testing.T) {
		t.Setenv(env.CARAPACE_SHELL, "")
		_, vals := common.FromInvokedAction(ActionBuiltins().Invoke(carapace.NewContext("")))
		if len(vals) != 4 {
			t.Errorf("expected unfiltered values, got %v", vals)
		}
	})
}
