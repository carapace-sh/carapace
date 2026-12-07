package powershell

import (
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/env"
)

// Patch replaces the current word (last argument) with the one parsed from
// the command line passed through `CARAPACE_COMPLINE`.
//
// The powershell snippet keeps the AST-derived elements for the arguments but
// passes the raw command line up to the cursor as well, so that open and
// partially quoted current words are handled by the lexer instead of relying
// on the quote-stripped AST truncation.
//
// Shells or older snippets not passing `CARAPACE_COMPLINE` keep the args as-is.
func Patch(args []string) []string {
	compline := env.Compline()
	if compline == "" || len(args) < 2 {
		return args
	}

	ctx := shlex.Complete(compline, shlex.Powershell)
	if len(ctx.Words) == 0 {
		return args
	}
	return append(args[:len(args)-1], ctx.CurrentWord)
}
