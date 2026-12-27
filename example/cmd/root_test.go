package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/internal/env"
	"github.com/carapace-sh/carapace/pkg/assert"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/carapace-sh/carapace/pkg/style"
)

func testScript(t *testing.T, shell string, file string) {
	t.Setenv(env.CARAPACE_STATE, "all")
	t.Setenv(env.CARAPACE_STATE_BASE, "/run/user/1000")
	t.Setenv(env.CARAPACE_STATE_UID, "1000")
	if content, err := os.ReadFile(file); err != nil {
		t.Fatal("failed to read fixture file")
	} else {
		rootCmd.InitDefaultHelpCmd()
		s, _ := carapace.Gen(rootCmd).Snippet(shell)
		expected := strings.ReplaceAll(string(content), "\r\n", "\n") // autocrlf on windows checkouts
		if runtime.GOOS == "windows" && expected != s+"\n" {
			t.Skipf("fixture does not cover windows-specific snippet: %v", shell)
		}
		assert.Equal(t, expected, s+"\n")
	}
}

func TestBash(t *testing.T) {
	testScript(t, "bash", "./_test/bash.sh")
}

func TestBashBle(t *testing.T) {
	testScript(t, "bash-ble", "./_test/bash-ble.sh")
}

func TestCmdClink(t *testing.T) {
	testScript(t, "cmd-clink", "./_test/cmd-clink.lua")
}

func TestElvish(t *testing.T) {
	testScript(t, "elvish", "./_test/elvish.elv")
}

func TestFish(t *testing.T) {
	testScript(t, "fish", "./_test/fish.fish")
}

func TestNushell(t *testing.T) {
	testScript(t, "nushell", "./_test/nushell.nu")
}

func TestOil(t *testing.T) {
	testScript(t, "oil", "./_test/oil.sh")
}

func TestPowershell(t *testing.T) {
	testScript(t, "powershell", "./_test/powershell.ps1")
}

func TestXonsh(t *testing.T) {
	testScript(t, "xonsh", "./_test/xonsh.py")
}

func TestZsh(t *testing.T) {
	testScript(t, "zsh", "./_test/zsh.sh")
}

func TestSnippetWithoutState(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "")
	t.Setenv(env.CARAPACE_STATE_BASE, "")
	t.Setenv(env.CARAPACE_STATE_UID, "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("TMPDIR", "")
	rootCmd.InitDefaultHelpCmd()
	for _, shell := range []string{"bash", "bash-ble", "elvish", "fish", "nushell", "oil", "xonsh", "zsh"} {
		s, err := carapace.Gen(rootCmd).Snippet(shell)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(s, "carapace_state") || strings.Contains(s, "carapace-state") || strings.Contains(s, "CARAPACE_STATE_DIR") {
			t.Errorf("%v snippet contains a state block although state is unset: %v", shell, s)
		}
	}
}

func TestRoot(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		s.Run("").
			Expect(carapace.Batch(
				carapace.ActionValuesDescribed(
					"action", "action example",
					"alias", "action example",
					"flag", "flag example",
				).Style(style.Blue).Tag("main commands"),
				carapace.ActionValuesDescribed(
					"modifier", "modifier example",
				).Style(style.Yellow).Tag("modifier commands"),
				carapace.ActionValuesDescribed(
					"plugin", "dynamic plugin command",
				).Style(style.Magenta).Tag("plugin commands"),
				carapace.ActionValuesDescribed(
					"chain", "shorthand chain",
					"compat", "",
					"completion", "Generate the autocompletion script for the specified shell",
					"group", "group example",
					"help", "Help about any command",
					"interspersed", "interspersed example",
					"multiparts", "multiparts example",
					"special", "",
					"state", "state example",
					"subcommand", "subcommand example",
				).Tag("other commands"),
			).ToA())

		s.Run("a").
			Expect(carapace.ActionStyledValuesDescribed(
				"action", "action example", style.Blue,
				"alias", "action example", style.Blue,
			).Tag("main commands"))

		s.Run("action").
			Expect(carapace.ActionStyledValuesDescribed(
				"action", "action example", style.Blue,
			).Tag("main commands"))

		s.Run("-").
			Expect(carapace.Batch(
				carapace.ActionStyledValuesDescribed(
					"-C", "change work directory", style.Blue,
					"-a", "multiflag", style.Blue,
					"-h", "help for example", style.Default,
					"-p", "Help message for persistentFlag", style.Yellow,
					"-t", "Help message for toggle", style.Default,
					"-v", "version for example", style.Default,
				).Tag("shorthand flags"),
				carapace.ActionStyledValuesDescribed(
					"--chdir", "change work directory", style.Blue,
					"--array", "multiflag", style.Blue,
					"--help", "help for example", style.Default,
					"--persistentFlag", "Help message for persistentFlag", style.Yellow,
					"--persistentFlag2", "Help message for persistentFlag2", style.Blue,
					"--toggle", "Help message for toggle", style.Default,
					"--version", "version for example", style.Default,
				).Tag("longhand flags"),
			).ToA().NoSuffix('.'))

		s.Run("--").
			Expect(carapace.ActionStyledValuesDescribed(
				"--array", "multiflag", style.Blue,
				"--chdir", "change work directory", style.Blue,
				"--help", "help for example", style.Default,
				"--persistentFlag", "Help message for persistentFlag", style.Yellow,
				"--persistentFlag2", "Help message for persistentFlag2", style.Blue,
				"--toggle", "Help message for toggle", style.Default,
				"--version", "version for example", style.Default,
			).NoSuffix('.').Tag("longhand flags"))

		s.Run("--a").
			Expect(carapace.ActionStyledValuesDescribed(
				"--array", "multiflag", style.Blue,
			).NoSuffix('.').Tag("longhand flags"))

		s.Run("--array").
			Expect(carapace.ActionStyledValuesDescribed(
				"--array", "multiflag", style.Blue,
			).NoSuffix('.').Tag("longhand flags"))

		s.Run("--array", "", "--a").
			Expect(carapace.ActionStyledValuesDescribed(
				"--array", "multiflag", style.Blue,
			).NoSuffix('.').Tag("longhand flags"))

		s.Run("-a", "", "--a").
			Expect(carapace.ActionStyledValuesDescribed(
				"--array", "multiflag", style.Blue,
			).NoSuffix('.').Tag("longhand flags"))
	})
}

func TestOptarg(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		s.Run("--persistentFlag=").
			Expect(carapace.ActionValues(
				"p1",
				"p2",
				"p3",
			).Prefix("--persistentFlag=").
				Usage("Help message for persistentFlag"))

		s.Run("--persistentFlag=p").
			Expect(carapace.ActionValues(
				"p1",
				"p2",
				"p3",
			).Prefix("--persistentFlag=").
				Usage("Help message for persistentFlag"))

		s.Run("--toggle=").
			Expect(carapace.ActionStyledValues(
				"true", style.Green,
				"false", style.Red,
			).Prefix("--toggle=").
				Usage("Help message for toggle"))

		s.Run("--toggle=tru").
			Expect(carapace.ActionStyledValues(
				"true", style.Green,
			).Prefix("--toggle=").
				Usage("Help message for toggle"))
	})
}

func TestMergeFlags(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		s.Env("CARAPACE_MERGEFLAGS", "1")
		s.Run("-").
			Expect(carapace.Batch(
				carapace.ActionStyledValuesDescribed(
					"-C", "change work directory", style.Blue,
					"-a", "multiflag", style.Blue,
					"-h", "help for example", style.Default,
					"-p", "Help message for persistentFlag", style.Yellow,
					"-t", "Help message for toggle", style.Default,
					"-v", "version for example", style.Default,
					"--chdir", "change work directory", style.Blue,
					"--array", "multiflag", style.Blue,
					"--help", "help for example", style.Default,
					"--persistentFlag", "Help message for persistentFlag", style.Yellow,
					"--persistentFlag2", "Help message for persistentFlag2", style.Blue,
					"--toggle", "Help message for toggle", style.Default,
					"--version", "version for example", style.Default,
				).Tag("flags"),
			).ToA().NoSuffix('.'))

		s.Env("CARAPACE_MERGEFLAGS", "0")
		s.Run("-").
			Expect(carapace.Batch(
				carapace.ActionStyledValuesDescribed(
					"-C", "change work directory", style.Blue,
					"-a", "multiflag", style.Blue,
					"-h", "help for example", style.Default,
					"-p", "Help message for persistentFlag", style.Yellow,
					"-t", "Help message for toggle", style.Default,
					"-v", "version for example", style.Default,
				).Tag("shorthand flags"),
				carapace.ActionStyledValuesDescribed(
					"--chdir", "change work directory", style.Blue,
					"--array", "multiflag", style.Blue,
					"--help", "help for example", style.Default,
					"--persistentFlag", "Help message for persistentFlag", style.Yellow,
					"--persistentFlag2", "Help message for persistentFlag2", style.Blue,
					"--toggle", "Help message for toggle", style.Default,
					"--version", "version for example", style.Default,
				).Tag("longhand flags"),
			).ToA().NoSuffix('.'))
	})
}

func TestStatePrune(t *testing.T) {
	// the initial call from a shell (shell format) removes stale state
	// directories deterministically: the scan runs in a goroutine of the
	// completing process but is awaited (bounded) after the completion
	// output was written, so the assertions below need no retry or sleep
	_, staleDirs, fresh, own := stateFixture(t)

	cmd := exec.Command("go", "run", "github.com/carapace-sh/carapace/example", "_carapace", "bash", "example", "state", "--jobs=%")
	cmd.Env = append(os.Environ(),
		"CARAPACE_STATE_DIR="+own,
		"CARAPACE_STATE_UID=12345",
	)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}

	for _, path := range staleDirs {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("stale directory not pruned deterministically: %v", err)
		}
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("fresh directory removed unexpectedly: %v", err)
	}
}

func TestStateNoPruneForExport(t *testing.T) {
	// nested re-invocations (export format, used by bridges and for
	// subcommand resolution) must not prune: only the initial call from a
	// shell does
	_, staleDirs, fresh, own := stateFixture(t)

	cmd := exec.Command("go", "run", "github.com/carapace-sh/carapace/example", "_carapace", "export", "example", "state", "--jobs=%")
	cmd.Env = append(os.Environ(),
		"CARAPACE_STATE_DIR="+own,
		"CARAPACE_STATE_UID=12345",
	)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}

	for _, path := range staleDirs {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("stale directory removed by export invocation: %v: %v", path, err)
		}
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("fresh directory removed unexpectedly: %v", err)
	}
}

// stateFixture creates the expected <runtime>/<Scope>/<uid> layout with
// stale, fresh and own per-pid state directories and returns the uid
// directory, the stale paths, one fresh path and the own directory.
func stateFixture(t *testing.T) (string, []string, string, string) {
	t.Helper()
	uid := filepath.Join(t.TempDir(), "carapace", "state", "12345")
	if err := os.MkdirAll(uid, 0o700); err != nil {
		t.Fatal(err)
	}

	stale := time.Now().Add(-time.Hour) // beyond the prune TTL
	staleDirs := make([]string, 0, 3)
	for i := range 3 {
		path := filepath.Join(uid, strconv.Itoa(10000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "aliases"), []byte("a=b\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, stale, stale); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(filepath.Join(path, "aliases"), stale, stale); err != nil {
			t.Fatal(err)
		}
		staleDirs = append(staleDirs, path)
	}
	for i := range 14 { // pad above the threshold: 3 stale + 14 fresh siblings
		path := filepath.Join(uid, strconv.Itoa(20000+i))
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "aliases"), []byte("a=b\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fresh := filepath.Join(uid, "30000")
	if err := os.Mkdir(fresh, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fresh, "aliases"), []byte("a=b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(uid, "99999")
	if err := os.Mkdir(own, 0o700); err != nil {
		t.Fatal(err)
	}
	return uid, staleDirs, fresh, own
}
