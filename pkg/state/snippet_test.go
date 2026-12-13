package state

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupErrors(t *testing.T) {
	if _, err := Setup("csh", Builtins); err == nil {
		t.Fatal("expected error for unsupported shell")
	}
	if _, err := Snippet("csh", ""); err == nil {
		t.Fatal("expected error for unsupported shell")
	}
	if _, err := Setup("bash", NamedDirectories); err == nil || !strings.Contains(err.Error(), "does not provide") {
		t.Fatalf("expected missing producer error, got %v", err)
	}
}

func TestSetupSplicesItemsInOrder(t *testing.T) {
	fragment, err := Setup("zsh", NamedDirectories, Builtins, Aliases)
	if err != nil {
		t.Fatal(err)
	}
	hashdirs := strings.Index(fragment, NamedDirectories)
	builtins := strings.Index(fragment, Builtins)
	aliases := strings.Index(fragment, Aliases)
	if hashdirs > builtins || builtins > aliases {
		t.Error("statements not in requested order")
	}
}

// execDialect describes how to run a state fragment in a real shell.
type execDialect struct {
	binary  string   // executable to look up
	args    []string // arguments before the script path
	wrapper func(fragment string) string
	content string // state file statement writing the marker
}

var execDialects = map[string]execDialect{
	"bash": {
		binary: "bash",
		wrapper: func(fragment string) string {
			return "function tf {\n" + fragment + "printf 'STATE=%s\\n' \"$CARAPACE_SHELL_STATE\"\n}\ntf\n"
		},
		content: `printf 'ran\n' > "$_carapace_state/marker"`,
	},
	"zsh": {
		binary: "zsh",
		args:   []string{"-f"},
		wrapper: func(fragment string) string {
			return "function tf {\n" + fragment + "printf 'STATE=%s\\n' \"$CARAPACE_SHELL_STATE\"\n}\ntf\n"
		},
		content: `printf 'ran\n' > "$_carapace_state/marker"`,
	},
	"fish": {
		binary: "fish",
		wrapper: func(fragment string) string {
			return "function tf\n" + fragment + "printf 'STATE=%s\\n' \"$CARAPACE_SHELL_STATE\"\nend\ntf\n"
		},
		content: `printf 'ran\n' > "$_carapace_state/marker"`,
	},
	"nushell": {
		binary: "nu",
		wrapper: func(fragment string) string {
			return fragment + "print $carapace_state\n"
		},
		content: `'ran' | save -f ($carapace_state | path join "marker")`,
	},
	"elvish": {
		binary: "elvish",
		wrapper: func(fragment string) string {
			return "use path\nuse os\n" + fragment + "print $carapace-state\n"
		},
		content: `print ran > (path:join $carapace-state marker)`,
	},
	"xonsh": {
		binary: "xonsh",
		args:   []string{"--no-rc"},
		wrapper: func(fragment string) string {
			return "carapace_env = {'CARAPACE_SHELL': 'xonsh'}\n" + fragment + "print(carapace_env['CARAPACE_SHELL_STATE'])\n"
		},
		content: `with open(os.path.join(carapace_state, 'marker'), 'w') as f: f.write('ran\n')`,
	},
}

func TestSetupExecution(t *testing.T) {
	for name, dialect := range execDialects {
		t.Run(name, func(t *testing.T) {
			binary, err := exec.LookPath(dialect.binary)
			if err != nil {
				t.Skipf("%v not available", dialect.binary)
			}

			fragment, err := Snippet(name, dialect.content)
			if err != nil {
				t.Fatal(err)
			}
			script := dialect.wrapper(fragment)

			run := func(env ...string) string {
				t.Helper()
				path := filepath.Join(t.TempDir(), "script")
				if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(binary, append(dialect.args, path)...)
				cmd.Env = append(os.Environ(), "CARAPACE_SHELL_STATE=preexisting")
				cmd.Env = append(cmd.Env, env...)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v: %v", err, string(out))
				}
				return string(out)
			}

			clean := t.TempDir()
			out := run("XDG_RUNTIME_DIR=" + clean)
			if findFile(t, clean, "marker") == "" {
				t.Errorf("clean run did not write the state file: %v", out)
			}
			if !strings.Contains(out, filepath.Join(clean, "carapace", "state")) {
				t.Errorf("clean run state: %v", out)
			}

			fallback := t.TempDir()
			out = run("XDG_RUNTIME_DIR=", "TMPDIR="+fallback)
			if findFile(t, fallback, "marker") == "" {
				t.Errorf("fallback run did not write the state file: %v", out)
			}
			if !strings.Contains(out, filepath.Join(fallback, "carapace", "state")) {
				t.Errorf("fallback run state: %v", out)
			}

			if tmp, err := os.Stat("/tmp"); err != nil || ownedByCurrentUser(tmp) {
				t.Skip("/tmp not usable as world-writable fallback")
			}
			out = run("XDG_RUNTIME_DIR=/tmp", "TMPDIR=/tmp")
			if marker := findFile(t, "/tmp/carapace", "marker"); marker != "" {
				t.Errorf("world-writable base was used: %v: %v", marker, out)
			}
			if strings.Contains(out, filepath.Join("/tmp", "carapace", "state")) {
				t.Errorf("world-writable run state: %v", out)
			}

			planted := t.TempDir()
			if err := os.MkdirAll(filepath.Join(planted, "elsewhere"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(planted, "elsewhere"), filepath.Join(planted, "carapace")); err != nil {
				t.Skip(err)
			}
			out = run("XDG_RUNTIME_DIR=" + planted)
			if marker := findFile(t, planted, "marker"); marker != "" {
				t.Errorf("planted run wrote the state file: %v: %v", marker, out)
			}
			if strings.Contains(out, filepath.Join(planted, "carapace", "state")) {
				t.Errorf("planted run state: %v", out)
			}
		})
	}
}

// findFile returns the path of the single file with the given name
// below root, or "".
func findFile(t *testing.T, root, name string) string {
	t.Helper()
	found := ""
	filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == name && !entry.IsDir() {
			found = path
		}
		return nil
	})
	return found
}
