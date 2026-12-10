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
}
