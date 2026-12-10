package zsh

import (
	"strings"
	"testing"
)

func TestSnippetDoesNotDumpFullHashTable(t *testing.T) {
	single := SnippetSingle("example", false)
	if strings.Contains(single, "$(hash -d)") {
		t.Errorf("single snippet dumps full hash -d table into CARAPACE_ZSH_HASH_DIRS:\n%v", single)
	}
	if !strings.Contains(single, `CARAPACE_ZSH_HASH_DIRS="${hashdirs}"`) {
		t.Errorf("single snippet does not pass only the needed entry:\n%v", single)
	}
	if !strings.Contains(single, "nameddirs") {
		t.Errorf("single snippet does not look up the named directory for the current word:\n%v", single)
	}

	multi := SnippetMulti([]string{"example"}, "example", "")
	if strings.Contains(multi, "$(hash -d)") {
		t.Errorf("multi snippet dumps full hash -d table into CARAPACE_ZSH_HASH_DIRS:\n%v", multi)
	}
	if !strings.Contains(multi, `CARAPACE_ZSH_HASH_DIRS="${hashdirs}"`) {
		t.Errorf("multi snippet does not pass only the needed entry:\n%v", multi)
	}
	if !strings.Contains(multi, "nameddirs") {
		t.Errorf("multi snippet does not look up the named directory for the current word:\n%v", multi)
	}

	// The rendered snippet must keep the longest-match removal (%%/*):
	// with a single % the name of ~code/src/ma resolves to code/src and misses.
	// (In the Go template this is %%%%/*; Sprintf renders %%.)
	for name, snippet := range map[string]string{"single": single, "multi": multi} {
		if !strings.Contains(snippet, "%%/*") {
			t.Errorf("%s snippet does not use longest-match %%%%/* to extract the named directory:\n%v", name, snippet)
		}
		if strings.Contains(snippet, "%/*}") && !strings.Contains(snippet, "%%/*") {
			t.Errorf("%s snippet uses single %%/*, which breaks multi-segment paths:\n%v", name, snippet)
		}
		// Named directories are also needed for completed words before CURRENT
		// (e.g. a --chdir=~code/src flag value) and after '=' in the current word.
		if !strings.Contains(snippet, "##*=") {
			t.Errorf("%s snippet does not consider the value after '=' (e.g. --dir=~code/src):\n%v", name, snippet)
		}
		if !strings.Contains(snippet, "<=CURRENT") {
			t.Errorf("%s snippet does not consider words before CURRENT:\n%v", name, snippet)
		}
	}
}
