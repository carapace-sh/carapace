package shell

import (
	"net/url"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/internal/env"
	"github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/style"
	"github.com/carapace-sh/carapace/pkg/uid"
)

func Uid(host string, opts ...string) func(s string, _ uid.Context) (*url.URL, error) {
	return uid.UidF(env.Shell(), host, opts...)
}

// ActionBuiltins completes shell builtins
//
//	echo
//	cd
func ActionBuiltins() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		action := carapace.ActionValues(readShellKey(state.Builtins)...)
		switch env.Shell() {
		case "bash":
			action = action.Filter(".", ":", "[")
		case "fish":
			action = action.Filter("-", ".", ":", "[", "_")
		case "zsh":
			action = action.Filter("-", ".", ":", "[")
		}
		return action.UidF(Uid("builtin"))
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
		}).UidF(Uid("function"))
	}).Tag("shell functions")
}

// ActionJobSpecs completes shell job specifications
//
//	%1
//	%2
func ActionJobSpecs() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Jobs)...).UidF(func(s string, _ uid.Context) (*url.URL, error) {
			return Uid("job")(strings.TrimPrefix(s, "%"), nil) // the % prefix is shell syntax, not part of the identifier
		})
	}).Tag("job specs")
}

// ActionAliases completes shell aliases
//
//	ll
//	la
func ActionAliases() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Aliases)...).UidF(Uid("alias"))
	}).Tag("shell aliases")
}

// ActionVariables completes shell variable names
//
//	PATH
//	HOME
func ActionVariables() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Variables)...).UidF(Uid("variable"))
	}).Tag("shell variables")
}
