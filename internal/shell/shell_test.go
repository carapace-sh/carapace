package shell

import (
	"slices"
	"testing"
)

func TestShellsSynced(t *testing.T) {
	want := slices.Clone(shells)
	slices.Sort(want)

	// a shell missing from `shells` silently loses shell assumption and
	// compline patching in complete()
	for name, got := range map[string][]string{
		"snippet map": sortedShellNames(shellSnippets),
		"value map":   sortedShellNames(shellFuncs),
	} {
		if !slices.Equal(got, want) {
			t.Errorf("%v out of sync: got %v want %v", name, got, want)
		}
	}
}

func sortedShellNames[V any](m map[string]V) []string {
	got := make([]string, 0, len(m))
	for name := range m {
		if name != "export" { // the export format is not a shell
			got = append(got, name)
		}
	}
	slices.Sort(got)
	return got
}
