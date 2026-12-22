//go:build windows

package state

import (
	"strings"
	"testing"

	"github.com/carapace-sh/carapace/internal/env"
)

// TestSnippetElvishBaseEscaping checks that the elvish fragment embeds the
// base in single quotes: elvish treats backslashes inside double-quoted
// strings as escape sequences, so windows paths would be parse errors
// ("\U") or silently corrupted ("\r" as carriage return).
func TestSnippetElvishBaseEscaping(t *testing.T) {
	t.Run("backslash", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, `C:\Users\demo\AppData\Local`)
		fragment, err := Snippet("elvish", "echo marker")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(fragment, `path:join 'C:/Users/demo/AppData/Local'`) {
			t.Errorf("expected the slash-normalized base in single quotes, got %v", fragment)
		}
		if strings.Contains(fragment, `\`) {
			t.Errorf("expected no backslashes in the fragment, got %v", fragment)
		}
	})

	t.Run("quote", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, `C:\Users\d'emo`)
		fragment, err := Snippet("elvish", "echo marker")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(fragment, `path:join 'C:/Users/d''emo'`) {
			t.Errorf("expected the quote doubled, got %v", fragment)
		}
	})
}

// TestSnippetBaseSlashNormalization checks that fragments embed the
// base with forward slashes, so windows paths need no backslash
// escaping anywhere.
func TestSnippetBaseSlashNormalization(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_BASE, `C:\Users\demo\AppData\Local`)
	for _, shell := range []string{"nushell", "elvish", "xonsh", "bash", "fish", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			fragment, err := Snippet(shell, "echo marker")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(fragment, `C:/Users/demo/AppData/Local`) {
				t.Errorf("expected the slash-normalized base, got %v", fragment)
			}
			if strings.Contains(fragment, `\`) {
				t.Errorf("expected no backslashes, got %v", fragment)
			}
		})
	}
}

func TestSnippetElvishNoDevNull(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_BASE, `C:\Users\demo\AppData\Local`)
	fragment, err := Snippet("elvish", "echo marker")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fragment, "/dev/null") {
		t.Errorf("unexpected /dev/null redirect: elvish on windows cannot open it, and the try already swallows mkdir errors: %v", fragment)
	}
}
