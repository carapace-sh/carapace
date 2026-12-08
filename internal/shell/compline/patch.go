// Package compline provides patching of args for shells passing the command
// line through the `CARAPACE_COMPLINE` environment variable.
package compline

import (
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/env"
)

// Patch replaces args with words parsed from the command line passed
// through `CARAPACE_COMPLINE` using the lexer of the shell that passed it.
//
// The shells' snippets pass the raw compline (words up to the cursor) so that
// open quotes are handled by the lexer instead of being closed with an
// appended quote or stripped for the previous `xargs` workaround.
//
// The shell argument only selects the output format and might differ from the
// calling shell, so the lexer is determined by the latter (`CARAPACE_SHELL`
// overrides it). Shells or older snippets not passing `CARAPACE_COMPLINE`
// keep the args as-is.
func Patch(args []string, shell string) []string {
	compline, ok := env.LookupCompline()
	if !ok || compline == "" || len(args) == 0 {
		return args
	}

	format, ok := formats[shell]
	if !ok {
		return args
	}

	ctx := shlex.Complete(compline, format)
	if len(ctx.Words) == 0 {
		return args
	}
	return append(args[:1], ctx.Words...)
}

// formats maps shells passing `CARAPACE_COMPLINE` to their lexer format.
var formats = map[string]shlex.Format{
	"bash":       shlex.Bash,
	"bash-ble":   shlex.Bash,
	"cmd-clink":  shlex.Cmd,
	"fish":       shlex.Fish,
	"oil":        shlex.Oil,
	"powershell": shlex.Powershell,
	"tcsh":       shlex.Tcsh,
	"xonsh":      shlex.Xonsh,
	"zsh":        shlex.Zsh,
}
