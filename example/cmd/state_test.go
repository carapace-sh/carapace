package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/carapace-sh/carapace/pkg/style"
)

// stateDir creates the expected carapace/state/<uid>/<pid> layout with
// state files and returns the pid directory.
func stateDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"aliases":   "ll\nla\n",
		"builtins":  "echo\ncd\n.\n:\n[\n",
		"functions": "my_func\n_private_func\n",
		"jobs":      "%1\n%2\n",
		"variables": "PATH\nHOME\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestState(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		if runtime.GOOS == "windows" { // state is unix-only (ownedByCurrentUser)
			t.Skip("state directories are not supported on windows")
		}
		s.Env("CARAPACE_STATE_DIR", stateDir(t))
		s.Env("CARAPACE_SHELL", "bash")

		s.Run("state", "--aliases", "").
			Expect(carapace.ActionValues("ll", "la").Uid("bash", "alias").Tag("shell aliases").Usage("ActionAliases()"))

		s.Run("state", "--builtins", "").
			Expect(carapace.ActionValues("echo", "cd").Uid("bash", "builtin").Tag("shell builtins").Usage("ActionBuiltins()"))

		s.Run("state", "--functions", "").
			Expect(carapace.ActionValues("my_func").Uid("bash", "function").Tag("shell functions").Usage("ActionFunctions(false)"))

		s.Run("state", "--functions", "_").
			Expect(carapace.ActionStyledValuesDescribed("_private_func", "", style.Dim).Uid("bash", "function").Tag("shell functions").Usage("ActionFunctions(false)"))

		s.Run("state", "--jobs", "").
			Expect(carapace.ActionValues("%1", "%2").Uid("bash", "job").Tag("job specs").Usage("ActionJobSpecs()"))

		s.Run("state", "--variables", "").
			Expect(carapace.ActionValues("PATH", "HOME").Uid("bash", "variable").Tag("shell variables").Usage("ActionVariables()"))
	})
}

func TestStateWithoutShell(t *testing.T) {
	// standalone invocations without an assumed calling shell degrade
	// to no uid and no per-shell builtin filtering
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		if runtime.GOOS == "windows" { // state is unix-only (ownedByCurrentUser)
			t.Skip("state directories are not supported on windows")
		}
		s.Env("CARAPACE_STATE_DIR", stateDir(t))
		s.Env("CARAPACE_SHELL", "")

		s.Run("state", "--aliases", "").
			Expect(carapace.ActionValues("ll", "la").Tag("shell aliases").Usage("ActionAliases()"))

		s.Run("state", "--builtins", "").
			Expect(carapace.ActionValues("echo", "cd", ".", ":", "[").Tag("shell builtins").Usage("ActionBuiltins()"))

		s.Run("state", "--jobs", "").
			Expect(carapace.ActionValues("%1", "%2").Tag("job specs").Usage("ActionJobSpecs()"))
	})
}
