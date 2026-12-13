package carapace

import (
	"os"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/style"
)

const maxStateLines = 100000

// readShellKey reads values from the state file of the given key within
// the state directory provided by the calling shell through
// CARAPACE_SHELL_STATE, falling back to the legacy CARAPACE_SHELL_<KEY>
// environment variable when unavailable.
func readShellKey(name string) []string {
	if content := state.Value(name); content != "" {
		return stateLines(content)
	}
	return strings.Fields(os.Getenv("CARAPACE_SHELL_" + strings.ToUpper(name)))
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

// ActionShellBuiltins completes shell builtins
//
//	echo
//	cd
func ActionShellBuiltins() Action {
	return ActionCallback(func(c Context) Action {
		action := ActionValues(readShellKey("builtins")...)
		switch os.Getenv("CARAPACE_SHELL") {
		case "bash":
			action = action.Filter(".", ":", "[")
		case "fish":
			action = action.Filter("-", ".", ":", "[", "_")
		case "zsh":
			action = action.Filter("-", ".", ":", "[")
		}
		return action
	}).Tag("shell builtins")
}

// ActionShellFunctions completes shell functions
//
//	my_func
//	_my_private_func
func ActionShellFunctions(hidden bool) Action {
	return ActionCallback(func(c Context) Action {
		vals := readShellKey("functions")
		if !hidden && !strings.HasPrefix(c.Value, "_") {
			vals = slices.DeleteFunc(vals, func(s string) bool { return strings.HasPrefix(s, "_") })
		}
		return ActionValues(vals...).StyleF(func(s string, sc style.Context) string {
			if strings.HasPrefix(s, "_") {
				return style.Dim
			}
			return style.Default
		})
	}).Tag("shell functions")
}

// ActionShellJobSpecs completes shell job specifications
//
//	%1
//	%2
func ActionShellJobSpecs() Action {
	return ActionCallback(func(c Context) Action {
		return ActionValues(readShellKey("jobs")...)
	}).Tag("job specs")
}

// ActionShellAliases completes shell aliases
//
//	ll
//	la
func ActionShellAliases() Action {
	return ActionCallback(func(c Context) Action {
		return ActionValues(readShellKey("aliases")...)
	}).Tag("shell aliases")
}

// ActionShellVariables completes shell variable names
//
//	PATH
//	HOME
func ActionShellVariables() Action {
	return ActionCallback(func(c Context) Action {
		return ActionValues(readShellKey("variables")...)
	}).Tag("shell variables")
}
