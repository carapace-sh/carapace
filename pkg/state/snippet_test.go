package state

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace/internal/env"
)

func TestBase(t *testing.T) {
	clean := t.TempDir()

	t.Run("override", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "/somewhere/over/the/rainbow")
		t.Setenv("XDG_RUNTIME_DIR", "")
		t.Setenv("TMPDIR", "")
		if got := Base(); got != "/somewhere/over/the/rainbow" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("xdg", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TMPDIR", "")
		t.Setenv("XDG_RUNTIME_DIR", clean)
		if got := Base(); got != clean {
			t.Errorf("got %v", got)
		}
	})

	t.Run("tmpdir-fallback", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("XDG_RUNTIME_DIR", "")
		fallback := t.TempDir()
		t.Setenv("TMPDIR", fallback)
		if got := Base(); got != fallback {
			t.Errorf("got %v", got)
		}
	})

	t.Run("unset", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("XDG_RUNTIME_DIR", "")
		t.Setenv("TMPDIR", "")
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("symlinked", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		target := t.TempDir()
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(target, link); err != nil {
			t.Skip(err)
		}
		t.Setenv("TMPDIR", "")
		t.Setenv("XDG_RUNTIME_DIR", link)
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("relative", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TMPDIR", "")
		t.Setenv("XDG_RUNTIME_DIR", "relative/path")
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("world-writable", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		worldWritable := t.TempDir()
		if err := os.Chmod(worldWritable, 0o777); err != nil {
			t.Fatal(err)
		}
		t.Setenv("TMPDIR", "")
		t.Setenv("XDG_RUNTIME_DIR", worldWritable)
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("group-writable", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		groupWritable := t.TempDir()
		if err := os.Chmod(groupWritable, 0o770); err != nil {
			t.Fatal(err)
		}
		t.Setenv("TMPDIR", "")
		t.Setenv("XDG_RUNTIME_DIR", groupWritable)
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("missing", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TMPDIR", "")
		t.Setenv("XDG_RUNTIME_DIR", filepath.Join(t.TempDir(), "missing"))
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("newline", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TMPDIR", "")
		t.Setenv("XDG_RUNTIME_DIR", t.TempDir()+"\nX")
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("world-writable-tmp", func(t *testing.T) {
		if tmp, err := os.Stat("/tmp"); err != nil || ownedByCurrentUser(tmp) {
			t.Skip("/tmp not usable as world-writable fallback")
		}
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TMPDIR", "")
		t.Setenv("XDG_RUNTIME_DIR", "/tmp")
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})
}

func TestEscapeBase(t *testing.T) {
	for _, tc := range []struct {
		escape func(string) string
		base   string
		want   string
	}{
		{escapePosix, `/tmp/a"b$c\d`, `/tmp/a\"b\$c\\d`},
		{escapePosix, "/tmp/a`b", "/tmp/a\\`b"},
		{escapeFish, `/tmp/a"b$c\d`, `/tmp/a\"b\$c\\d`},
		{escapeNushell, `/tmp/a"b$c\d`, `/tmp/a\"b$c\\d`},
		{escapeElvish, `/tmp/a"b$c\d`, `/tmp/a\"b$c\\d`},
		{escapeXonsh, `/tmp/a"b$c\d`, `/tmp/a"b$c\\d`},
		{escapeXonsh, "/tmp/a'b", "/tmp/a\\'b"},
	} {
		if got := tc.escape(tc.base); got != tc.want {
			t.Errorf("escape(%q) = %q, want %q", tc.base, got, tc.want)
		}
	}
}

func TestSetupErrors(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_BASE, "/run/user/1000")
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

func TestSetupNoBase(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_BASE, "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("TMPDIR", "")
	fragment, err := Setup("bash", Builtins)
	if err != nil {
		t.Fatal(err)
	}
	if fragment != "" {
		t.Fatalf("expected empty fragment without base, got %v", fragment)
	}
}

func TestSetupSplicesItemsInOrder(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_BASE, "/run/user/1000")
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

// shellEnv returns the environment without the runtime base variables,
// so that the fragment proves it relies on the baked base alone.
func shellEnv(extra ...string) []string {
	result := make([]string, 0, len(os.Environ())+len(extra))
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "XDG_RUNTIME_DIR=") ||
			strings.HasPrefix(entry, "TMPDIR=") ||
			strings.HasPrefix(entry, env.CARAPACE_STATE_BASE+"=") {
			continue
		}
		result = append(result, entry)
	}
	return append(result, extra...)
}

func TestSetupExecution(t *testing.T) {
	for name, dialect := range execDialects {
		t.Run(name, func(t *testing.T) {
			binary, err := exec.LookPath(dialect.binary)
			if err != nil {
				t.Skipf("%v not available", dialect.binary)
			}

			run := func(fragment string) string {
				t.Helper()
				script := dialect.wrapper(fragment)
				path := filepath.Join(t.TempDir(), "script")
				if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(binary, append(dialect.args, path)...)
				cmd.Env = shellEnv("CARAPACE_SHELL_STATE=preexisting")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v: %v", err, string(out))
				}
				return string(out)
			}

			clean := t.TempDir()
			t.Setenv(env.CARAPACE_STATE_BASE, "")
			t.Setenv("TMPDIR", "")
			t.Setenv("XDG_RUNTIME_DIR", clean)
			fragment, err := Snippet(name, dialect.content)
			if err != nil {
				t.Fatal(err)
			}
			if fragment == "" {
				t.Fatal("expected fragment")
			}
			out := run(fragment)
			if findFile(t, clean, "marker") == "" {
				t.Errorf("clean run did not write the state file: %v", out)
			}
			if !strings.Contains(out, filepath.Join(clean, "carapace", "state")) {
				t.Errorf("clean run state: %v", out)
			}

			fallback := t.TempDir()
			t.Setenv("XDG_RUNTIME_DIR", "")
			t.Setenv("TMPDIR", fallback)
			fragment, err = Snippet(name, dialect.content)
			if err != nil {
				t.Fatal(err)
			}
			if fragment == "" {
				t.Fatal("expected fragment")
			}
			out = run(fragment)
			if findFile(t, fallback, "marker") == "" {
				t.Errorf("fallback run did not write the state file: %v", out)
			}
			if !strings.Contains(out, filepath.Join(fallback, "carapace", "state")) {
				t.Errorf("fallback run state: %v", out)
			}

			readOnly := t.TempDir()
			scope := filepath.Join(readOnly, Scope, "1000")
			if err := os.MkdirAll(scope, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(scope, 0o500); err != nil {
				t.Fatal(err)
			}
			t.Setenv("TMPDIR", "")
			t.Setenv("XDG_RUNTIME_DIR", readOnly)
			fragment, err = Snippet(name, dialect.content)
			if err != nil {
				t.Fatal(err)
			}
			if fragment == "" {
				t.Fatal("expected fragment")
			}
			out = run(fragment)
			if strings.Contains(out, filepath.Join(readOnly, "carapace", "state")) {
				t.Errorf("read-only scope was used: %v", out)
			}
			if marker := findFile(t, readOnly, "marker"); marker != "" {
				t.Errorf("read-only scope was written: %v", marker)
			}
		})
	}
}

// findFile returns the path of the single file with the given name
// below root, or "".
func findFile(t *testing.T, root, name string) string {
	t.Helper()
	found := ""
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == name && !entry.IsDir() {
			found = path
		}
		return nil
	}); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return found
}
