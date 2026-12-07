package bash_ble

import (
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/env"
)

// Patch replaces args with words parsed from the command line passed
// through `CARAPACE_COMPLINE`.
//
// The bash-ble snippet passes the raw compline (words up to the cursor) so that
// open quotes are handled by the lexer instead of being closed with an
// appended quote (the previous `xargs` workaround).
//
// Shells or older snippets not passing `CARAPACE_COMPLINE` keep the args as-is.
func Patch(args []string) []string {
	compline := env.Compline()
	if compline == "" {
		return args
	}

	ctx := shlex.Complete(compline, shlex.Bash)
	if len(ctx.Words) == 0 || len(args) == 0 {
		return args
	}
	return append(args[:1], ctx.Words...)
}
