package shell

import (
	"slices"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/internal/env"
	"github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/style"
)

// ActionBuiltins completes shell builtins
//
//	echo
//	cd
func ActionBuiltins() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		action := carapace.ActionValues(readShellKey(state.Builtins)...)
		switch env.Shell() {
		case "bash", "bash-ble", "oil": // POSIX compgen builtins
			action = action.Filter(".", ":", "[")
		case "fish":
			action = action.Filter("-", ".", ":", "[", "_")
		case "zsh":
			action = action.Filter("-", ".", ":", "[")
		}
		return action
	}).Tag("shell builtins")
}

// ActionFunctions completes shell functions
//
//	my_func
//	_my_private_func
func ActionFunctions(hidden bool) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		vals := readShellKey(state.Functions)
		if !hidden && !strings.HasPrefix(c.Value, "_") {
			vals = slices.DeleteFunc(vals, func(s string) bool { return strings.HasPrefix(s, "_") })
		}
		return carapace.ActionValues(vals...).StyleF(func(s string, sc style.Context) string {
			if strings.HasPrefix(s, "_") {
				return style.Dim
			}
			return style.Default
		})
	}).Tag("shell functions")
}

// ActionJobSpecs completes shell job specifications
//
//	%1
//	%2
func ActionJobSpecs() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Jobs)...)
	}).Tag("job specs")
}

// ActionAliases completes shell aliases
//
//	ll
//	la
func ActionAliases() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Aliases)...)
	}).Tag("shell aliases")
}

// ActionVariables completes shell variable names
//
//	PATH
//	HOME
func ActionVariables() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Variables)...)
	}).Tag("shell variables")
}
