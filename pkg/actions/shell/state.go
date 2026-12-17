package shell

import (
	"strings"

	"github.com/carapace-sh/carapace/pkg/state"
)

const maxStateLines = 100000

// readShellKey reads values from the state file of the given key within
// the state directory provided by the calling shell through
// CARAPACE_SHELL_STATE.
func readShellKey(name string) []string {
	return stateLines(state.Value(name))
}

func stateLines(content string) []string {
	vals := make([]string, 0, 64)
	for _, line := range strings.Split(content, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			vals = append(vals, line)
			if len(vals) >= maxStateLines {
				break
			}
		}
	}
	return vals
}
