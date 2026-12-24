package state

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace/internal/env"
	"github.com/carapace-sh/carapace/internal/log"
)

// catalog lists the standard state items in order.
var catalog = []string{NamedDirectories, Aliases, Builtins, Functions, Jobs, Variables}

// allExclusions lists state items left out of the "all" selection per
// shell because their producers are expensive; they remain selectable
// through an explicit list.
var allExclusions = map[string][]string{
	"fish": {Aliases},
}

// Selected returns the state items selected by CARAPACE_STATE for the
// given shell: unset or empty selects none, "all" selects every item
// the shell provides, otherwise a comma-separated list of item names;
// unknown names error. The returned items can be passed to Setup.
func Selected(shell string) ([]string, error) {
	value := os.Getenv(env.CARAPACE_STATE)
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	producers, ok := shellProducers[shell]
	if !ok {
		return nil, fmt.Errorf("shell %v does not provide state items", shell)
	}
	items := make([]string, 0, len(catalog))
	if strings.TrimSpace(value) == "all" {
		var excluded []string
		if exclusions, ok := allExclusions[shell]; ok {
			excluded = exclusions
		}
		for _, name := range catalog {
			if _, ok := producers[name]; !ok {
				continue
			}
			if slices.Contains(excluded, name) {
				continue
			}
			items = append(items, name)
		}
		return items, nil
	}
	for _, name := range strings.Split(value, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("empty state item in %v", env.CARAPACE_STATE)
		}
		if _, ok := producers[name]; !ok {
			return nil, fmt.Errorf("shell %v does not provide state item %q", shell, name)
		}
		if slices.Contains(items, name) {
			continue
		}
		items = append(items, name)
	}
	return items, nil
}

// Indent prefixes every line including the first with the given
// prefix, for embedding a fragment into an indented context.
func Indent(script, prefix string) string {
	return prefix + strings.ReplaceAll(script, "\n", "\n"+prefix)
}

// SetupSelected returns the state fragment for the state items
// selected by CARAPACE_STATE (see Selected). An empty fragment is
// returned when no validated base exists or nothing is selected, so
// consumers omit the state block entirely. As consumers discard the
// error, invalid CARAPACE_STATE values are logged.
func SetupSelected(shell string) (string, error) {
	items, err := Selected(shell)
	if err != nil {
		log.LOG.Printf("state: %v", err)
		return "", err
	}
	if len(items) == 0 {
		return "", nil
	}
	return Setup(shell, items...)
}
