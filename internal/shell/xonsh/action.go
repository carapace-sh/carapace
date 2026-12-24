package xonsh

import (
	"encoding/json"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/common"
	"github.com/carapace-sh/carapace/internal/shell/compline"
)

var sanitizer = strings.NewReplacer( // TODO
	"\n", ``,
	"\t", ``,
)

type richCompletion struct {
	Value       string
	Display     string
	Description string
	Style       string
}

// ActionRawValues formats values for xonsh.
func ActionRawValues(currentWord string, meta common.Meta, values common.RawValues) string {
	// the value replaces the (partially) quoted token as a whole, so it is
	// quoted via carapace-shlex into a properly quoted one
	ctx := compline.Complete(shlex.Xonsh)

	vals := make([]richCompletion, len(values))
	for index, val := range values {
		val.Value = sanitizer.Replace(val.Value)

		appendSpace := !meta.Nospace.Matches(val.Value)

		val.Value = quoteValue(ctx, val.Value)

		if appendSpace {
			val.Value = val.Value + " "
		}

		vals[index] = richCompletion{
			Value:       val.Value,
			Display:     val.Display,
			Description: val.TrimmedDescription(),
			Style:       convertStyle("bg-default fg-default " + val.Style),
		}
	}
	m, _ := json.Marshal(vals)
	return string(m)
}

// quoteValue quotes a completion value for insertion, replacing the current
// word as a whole.
func quoteValue(ctx *shlex.CompletionContext, value string) string {
	if ctx != nil {
		switch ctx.QuotingState {
		case shlex.QUOTING_TRIPLE_STATE, shlex.QUOTING_TRIPLE_ESCAPING_STATE:
			// the triple-quoted insertion does not escape backslashes
			// first, so the value does not round-trip — replace the token
			// with a plain escaped string literal instead
			return "'" + shlex.Escape(value, shlex.Xonsh) + "'"
		}
	}
	// the fallback wrap covers characters shlex keeps inert in bareword
	// position but xonsh would still interpret: statement separators,
	// redirections, subprocess delimiters, globs, ...
	return compline.Quote(ctx, shlex.Xonsh, ` ()[]{}*$?\"|<>&;#`+"`", value)
}
