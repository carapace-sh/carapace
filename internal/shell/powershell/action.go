package powershell

import (
	"encoding/json"
	"fmt"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/common"
	"github.com/carapace-sh/carapace/internal/env"
	"github.com/carapace-sh/carapace/pkg/style"
	"github.com/carapace-sh/carapace/third_party/github.com/elves/elvish/pkg/ui"
)

var sanitizer = strings.NewReplacer( // TODO
	"\n", ``,
	"\t", ``,
)

type completionResult struct {
	CompletionText string
	ListItemText   string
	ToolTip        string
}

// CompletionResult doesn't like empty parameters, so just replace with space if needed.
func ensureNotEmpty(s string) string {
	if s == "" {
		return " "
	}
	return s
}

// ActionRawValues formats values for powershell.
func ActionRawValues(currentWord string, meta common.Meta, values common.RawValues) string {
	valueStyle := "default"
	if s := style.Carapace.Value; s != "" && ui.ParseStyling(s) != nil {
		valueStyle = s
	}

	descriptionStyle := "default"
	if s := style.Carapace.Description; s != "" && ui.ParseStyling(s) != nil {
		descriptionStyle = s
	}

	nocolor := env.ColorDisabled()
	tooltipEnabled := env.Tooltip()

	// quoting state of the current word: values are wrapped accordingly so
	// that powershell replaces the (partially) quoted token with a properly
	// quoted one (e.g. `"embeddedP2 with ` -> `"embeddedP2 with space"`)
	var openQuote string
	if compline := env.Compline(); compline != "" {
		ctx := shlex.Complete(compline, shlex.Powershell)
		switch ctx.QuotingState {
		case shlex.QUOTING_STATE:
			openQuote = `'`
		case shlex.QUOTING_ESCAPING_STATE:
			openQuote = `"`
		default:
			if raw := ctx.RawCurrentWord; len(raw) > 1 && (raw[0] == '"' || raw[0] == '\'') && raw[len(raw)-1] != raw[0] {
				openQuote = string(raw[0]) // partially quoted like `"embeddedP2 w"i`
			}
		}
	}

	vals := make([]completionResult, 0, len(values))
	for _, val := range values {
		if val.Value == "" {
			continue // must not be empty - any empty `''` parameter in CompletionResult causes an error
		}

		val.Value = sanitizer.Replace(val.Value)
		nospace := meta.Nospace.Matches(val.Value)

		switch openQuote {
		case `"`:
			val.Value = fmt.Sprintf("\"%v\"", escapeDoubleQuote(val.Value))
		case `'`:
			val.Value = fmt.Sprintf("'%v'", escapeSingleQuote(val.Value))
		default:
			if strings.ContainsAny(val.Value, ` {}()[]*$?\"|<>&(),;#`+"`") {
				val.Value = fmt.Sprintf("'%v'", val.Value)
			}
		}

		if !nospace {
			val.Value = val.Value + " "
		}

		if val.Style == "" || ui.ParseStyling(val.Style) == nil {
			val.Style = valueStyle
		}

		tooltip := " "
		if tooltipEnabled && val.Description != "" {
			switch nocolor {
			case true:
				tooltip = sanitizer.Replace(val.TrimmedDescription())
			default:
				tooltip = fmt.Sprintf("`e[%vm`e[%vm%v`e[21;22;23;24;25;29;39;49m",
					sgr(descriptionStyle+" bg-default"),
					sgr(descriptionStyle),
					sanitizer.Replace(val.TrimmedDescription()))
			}
			val.Description = ""
		}

		var listItemText string
		switch nocolor {
		case true:
			listItemText = sanitizer.Replace(val.Display)
			if val.Description != "" {
				listItemText = fmt.Sprintf("%v (%v)", listItemText, sanitizer.Replace(val.TrimmedDescription()))
			}
		default:
			listItemText = fmt.Sprintf("`e[21;22;23;24;25;29m`e[%vm%v`e[21;22;23;24;25;29;39;49m",
				sgr(val.Style),
				sanitizer.Replace(val.Display))
			if val.Description != "" {
				listItemText = listItemText + fmt.Sprintf("`e[%vm `e[%vm(%v)`e[21;22;23;24;25;29;39;49m",
					sgr(descriptionStyle+" bg-default"),
					sgr(descriptionStyle),
					sanitizer.Replace(val.TrimmedDescription()))
			}
			listItemText = listItemText + "`e[0m"
		}

		vals = append(vals, completionResult{
			CompletionText: val.Value,
			ListItemText:   ensureNotEmpty(listItemText),
			ToolTip:        ensureNotEmpty(tooltip),
		})
	}
	m, _ := json.Marshal(vals)
	return string(m)
}

func sgr(s string) string {
	if result := style.SGR(s); result != "" {
		return result
	}
	return "39;49"
}

// escapeSingleQuote escapes a value for insertion within a powershell
// single-quoted string (doubled single quotes).
func escapeSingleQuote(s string) string {
	return strings.ReplaceAll(s, `'`, `''`)
}

// escapeDoubleQuote escapes a value for insertion within a powershell
// double-quoted string (backtick escaping).
func escapeDoubleQuote(s string) string {
	return strings.NewReplacer(
		"`", "``",
		`"`, "`\"",
		"$", "`$",
	).Replace(s)
}
