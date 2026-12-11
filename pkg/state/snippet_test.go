package state

import (
	"strings"
	"testing"
)

func TestSnippet(t *testing.T) {
	for _, shell := range []string{"bash", "bash-ble", "oil", "zsh", "fish", "nushell", "elvish", "xonsh"} {
		t.Run(shell, func(t *testing.T) {
			snippet, err := Snippet(shell, "echo hello")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(snippet, "carapace") || !strings.Contains(snippet, "state") {
				t.Errorf("snippet does not use the %v scope:\n%v", Scope, snippet)
			}
			if shell != "nushell" && !strings.Contains(snippet, "700") { // nushell mkdir has no mode flag
				t.Errorf("snippet does not create the state directory with mode 700:\n%v", snippet)
			}
			if strings.Contains(snippet, "mktemp") {
				t.Errorf("snippet uses a temporary directory instead of the fixed per-pid scheme:\n%v", snippet)
			}
			if strings.Contains(snippet, "rm -rf") || strings.Contains(snippet, "rm ") {
				t.Errorf("snippet removes state directories instead of leaving cleanup to Prune:\n%v", snippet)
			}
			if !strings.Contains(snippet, "echo hello") {
				t.Errorf("snippet does not contain the given content:\n%v", snippet)
			}
		})
	}
}

func TestSnippetPosix(t *testing.T) {
	for _, shell := range []string{"bash", "bash-ble", "oil", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			snippet, err := Snippet(shell, "compgen -b > \"$_carapace_state/builtins\"")
			if err != nil {
				t.Fatal(err)
			}
			for _, expected := range []string{
				`"${XDG_RUNTIME_DIR:-${TMPDIR:-/tmp}}/carapace/state/${UID:-$(id -u)}/$$"`,
				"mkdir -m 700 -p",
				`[ -O "$_carapace_state" ]`,
				`export CARAPACE_SHELL_STATE="$_carapace_state"`,
				"unset CARAPACE_SHELL_STATE",
				`  compgen -b > "$_carapace_state/builtins"`,
			} {
				if !strings.Contains(snippet, expected) {
					t.Errorf("snippet does not contain %q:\n%v", expected, snippet)
				}
			}
		})
	}
}

func TestSnippetUnknownShell(t *testing.T) {
	if _, err := Snippet("csh", ""); err == nil {
		t.Fatal("expected error for unsupported shell")
	}
}
