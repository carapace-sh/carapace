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

// shellUid attaches the `<shell>://<tag>/<value>` uid scheme; standalone
// invocations without an assumed calling shell degrade to no uid.
func shellUid(action carapace.Action, tag string) carapace.Action {
	if shell := env.Shell(); shell != "" {
		return action.Uid(shell, tag)
	}
	return action
}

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
		return shellUid(action, "builtin")
	}).Tag("shell builtins")
}

// ActionFunctions completes shell functions
//
//	my_func
//	_my_private_func
//
// The hidden parameter includes underscore-prefixed functions, which
// are otherwise shown only when the current value starts with one.
func ActionFunctions(hidden bool) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		vals := readShellKey(state.Functions)
		if !hidden && !strings.HasPrefix(c.Value, "_") {
			vals = slices.DeleteFunc(vals, func(s string) bool { return strings.HasPrefix(s, "_") })
		}
		return shellUid(carapace.ActionValues(vals...).StyleF(func(s string, sc style.Context) string {
			if strings.HasPrefix(s, "_") {
				return style.Dim
			}
			return style.Default
		}), "function")
	}).Tag("shell functions")
}

// ActionJobSpecs completes shell job specifications
//
//	%1
//	%2
func ActionJobSpecs() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		action := carapace.ActionValues(readShellKey(state.Jobs)...)
		if shell := env.Shell(); shell != "" {
			action = action.UidF(func(s string, _ uid.Context) (*url.URL, error) {
				return uid.UidF(shell, "job")(strings.TrimPrefix(s, "%"), nil) // the % prefix is shell syntax, not part of the identifier
			})
		}
		return action
	}).Tag("shell jobs")
}

// ActionAliases completes shell aliases
//
//	ll
//	la
func ActionAliases() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return shellUid(carapace.ActionValues(readShellKey(state.Aliases)...), "alias")
	}).Tag("shell aliases")
}

// ActionVariables completes shell variable names
//
//	PATH
//	HOME
func ActionVariables() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return shellUid(carapace.ActionValues(readShellKey(state.Variables)...), "variable")
	}).Tag("shell variables")
}

// ActionExecutables completes builtins, functions, aliases, commands,
// and files
//
//	ls
//	./script.sh
func ActionExecutables() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.Batch(
			ActionBuiltins(),
			ActionFunctions(false),
			ActionAliases(),
			carapace.ActionExecutables(), // shell-defined entities first, filesystem second
			carapace.ActionFiles(),
		).ToA()
	})
}
