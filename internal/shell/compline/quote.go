package compline

import (
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/env"
)

// Complete returns the completion context of the command line passed through
// `CARAPACE_COMPLINE`, or nil if the snippet didn't pass one (older carapace
// versions, #1340).
func Complete(format shlex.Format) *shlex.CompletionContext {
	if compline := env.Compline(); compline != "" {
		return shlex.Complete(compline, format)
	}
	return nil
}

// Quote quotes a completion value for insertion, replacing the current word
// as a whole (e.g. `"embeddedP2 with ` -> `"embeddedP2 with space"`).
//
// The value is quoted via carapace-shlex in the quoting state of the
// compline, or with the bareword rules when no compline was passed. As a
// safety net, a value left bare by shlex but containing any of fallbackChars
// is wrapped in single quotes: those are considered inert by the bareword
// rules yet would still be interpreted by the shell. A value left bare is
// guaranteed to contain no quote characters, so the wrap needs no escaping.
func Quote(ctx *shlex.CompletionContext, format shlex.Format, fallbackChars string, value string) string {
	var quoted string
	if ctx != nil {
		quoted = ctx.Quote(value)
	} else {
		// older snippets don't pass CARAPACE_COMPLINE (#1340)
		quoted = shlex.Quote(value, format)
	}
	if quoted == value && strings.ContainsAny(value, fallbackChars) {
		quoted = "'" + shlex.Escape(value, format) + "'"
	}
	return quoted
}
