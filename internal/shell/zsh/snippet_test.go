package zsh

import (
	"strings"
	"testing"
)

func TestSnippetStateFile(t *testing.T) {
	for _, snippet := range []string{
		SnippetSingle("example", false),
		SnippetMulti([]string{"example"}, "example", ""),
	} {
		if strings.Contains(snippet, "$(hash -d)") {
			t.Errorf("snippet dumps full hash -d table into the environment:\n%v", snippet)
		}
		if strings.Contains(snippet, "CARAPACE_ZSH_HASH_DIRS") {
			t.Errorf("snippet references removed CARAPACE_ZSH_HASH_DIRS:\n%v", snippet)
		}
		if !strings.Contains(snippet, `CARAPACE_SHELL_STATE="${state_dir}"`) {
			t.Errorf("snippet does not pass the state directory:\n%v", snippet)
		}
		if !strings.Contains(snippet, `hash -d > "${state_dir}/hashdirs"`) {
			t.Errorf("snippet does not write the hash -d table to a state file:\n%v", snippet)
		}
		if !strings.Contains(snippet, `[ -O "${state_dir}" ]`) {
			t.Errorf("snippet does not check state directory ownership before writing:\n%v", snippet)
		}
		if !strings.Contains(snippet, `"${XDG_RUNTIME_DIR:-${TMPDIR:-/tmp}}/carapace/state/${UID:-$(id -u)}/$$"`) {
			t.Errorf("snippet does not use the fixed per-pid state directory:\n%v", snippet)
		}
		if strings.Contains(snippet, "rm -rf") {
			t.Errorf("snippet removes state directories in the shell instead of leaving cleanup to Go:\n%v", snippet)
		}
	}
}
