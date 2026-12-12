package state

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnippetUnknownShell(t *testing.T) {
	if _, err := Snippet("csh", ""); err == nil {
		t.Fatal("expected error for unsupported shell")
	}
}

func TestSnippetPosixExecution(t *testing.T) {
	bashPath, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}

	fragment, err := Snippet("bash", "echo CONTENT-RAN")
	if err != nil {
		t.Fatal(err)
	}
	script := "function tf {\n" + fragment + "printf 'STATE=%s\\n' \"$CARAPACE_SHELL_STATE\"\n}\ntf\n"

	run := func(base string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "script.sh")
		if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bashPath, path)
		cmd.Env = append(os.Environ(), "XDG_RUNTIME_DIR="+base, "CARAPACE_SHELL_STATE=preexisting")
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}

	clean := t.TempDir()
	got := run(clean)
	if !strings.Contains(got, "CONTENT-RAN") {
		t.Errorf("clean run did not execute the content: %v", got)
	}
	if !strings.Contains(got, "STATE="+filepath.Join(clean, "carapace", "state")) {
		t.Errorf("clean run state: %v", got)
	}

	planted := t.TempDir()
	if err := os.MkdirAll(filepath.Join(planted, "elsewhere"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(planted, "elsewhere"), filepath.Join(planted, "carapace")); err != nil {
		t.Skip(err)
	}
	if got := run(planted); got != "STATE=" {
		t.Errorf("planted run state: %v", got)
	}
}
