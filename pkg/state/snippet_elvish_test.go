//go:build windows

package state

import (
	"strings"
	"testing"

	"github.com/carapace-sh/carapace/internal/env"
)

func TestSnippetElvishBaseEscaping(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_BASE, `C:/Users/d'emo`)
	fragment, err := Snippet("elvish", "echo marker")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fragment, `path:join 'C:/Users/d''emo'`) {
		t.Errorf("expected the quote doubled, got %v", fragment)
	}
}

func TestSnippetElvishNoDevNull(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_BASE, "C:/Users/demo/AppData/Local")
	fragment, err := Snippet("elvish", "echo marker")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fragment, "/dev/null") {
		t.Errorf("unexpected /dev/null redirect: elvish on windows cannot open it, and the try already swallows mkdir errors: %v", fragment)
	}
}
