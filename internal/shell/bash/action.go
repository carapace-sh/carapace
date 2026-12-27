package bash

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/common"
	"github.com/carapace-sh/carapace/internal/env"
)

var sanitizer = strings.NewReplacer(
	"\n", ``,
	"\r", ``,
	"\t", ``,
)

var escapingQuotedReplacer = strings.NewReplacer(
	`\`, `\\`,
	`"`, `\"`,
	`$`, `\$`,
	"`", "\\`",
)

var escapingReplacer = strings.NewReplacer(
	`\`, `\\`,
	`&`, `\&`,
	`<`, `\<`,
	`>`, `\>`,
	"`", "\\`",
	`'`, `\'`,
	`"`, `\"`,
	`{`, `\{`,
	`}`, `\}`,
	`$`, `\$`,
	`#`, `\#`,
	`|`, `\|`,
	`?`, `\?`,
	`(`, `\(`,
	`)`, `\)`,
	`;`, `\;`,
	` `, `\ `,
	`[`, `\[`,
	`]`, `\]`,
	`*`, `\*`,
)

var displayReplacer = strings.NewReplacer(
	`${`, `\\\${`,
)

// commonPrefix returns the longest common prefix without splitting a character.
func commonPrefix(a, b string) string {
	i := 0
	for i < len(a) {
		_, size := utf8.DecodeRuneInString(a[i:])
		if !strings.HasPrefix(b[i:], a[i:i+size]) {
			break
		}
		i += size
	}
	return a[0:i]
}

func commonDisplayPrefix(values ...common.RawValue) (prefix string) {
	for index, val := range values {
		if index == 0 {
			prefix = val.Display
		} else {
			prefix = commonPrefix(prefix, val.Display)
		}
	}
	return
}

func commonValuePrefix(values ...common.RawValue) (prefix string) {
	for index, val := range values {
		if index == 0 {
			prefix = val.Value
		} else {
			prefix = commonPrefix(prefix, val.Value)
		}
	}
	return
}

// ActionRawValues formats values for bash.
func ActionRawValues(currentWord string, meta common.Meta, values common.RawValues) string {
	compline := env.Compline()
	ctx := shlex.Complete(compline, shlex.Bash)
	singleQuoted := ctx.QuotingState == shlex.QUOTING_STATE

	for index, value := range values {
		values[index].Value = strings.TrimPrefix(value.Value, wordbreakPrefix)
	}

	lastSegment := strings.TrimPrefix(currentWord, wordbreakPrefix) // last segment of currentWord split by COMP_WORDBREAKS

	// bash replaces the current word with the longest common prefix of all candidates,
	// so candidates that don't extend the current word would erase typed characters
	// (e.g. `~steam/D` also matching `~steam/d1/` case-insensitively).
	extended := make(common.RawValues, 0, len(values))
	for _, val := range values {
		if strings.HasPrefix(val.Value, lastSegment) {
			extended = append(extended, val)
		}
	}
	if len(extended) > 0 && len(extended) < len(values) {
		values = extended
	}

	if len(values) > 1 && commonDisplayPrefix(values...) != "" {
		// When all display values have the same prefix bash will insert it as partial completion (which skips prefixes/formatting).
		if valuePrefix := commonValuePrefix(values...); lastSegment != valuePrefix && strings.HasPrefix(valuePrefix, lastSegment) {
			// replace values with common value prefix as it extends the current word
			values = common.RawValuesFrom(valuePrefix)
		} else {
			// prevent insertion of partial display values by prefixing one with space
			values[0].Display = " " + values[0].Display
		}
		meta.Nospace.Add('*')
	}

	nospace := false
	vals := make([]string, len(values))
	for index, val := range values {
		if len(values) == 1 || compType != COMP_TYPE_LIST_SUCCESSIVE_TABS {
			nospace = nospace || meta.Nospace.Matches(val.Value)

			vals[index] = sanitizer.Replace(val.Value)
			switch {
			case singleQuoted:
				// Readline retains the opening single quote, so use matching quotes.
				vals[index] = "'" + strings.ReplaceAll(vals[index], "'", `'\''`) + "'"
			case strings.HasPrefix(vals[index], "~"): // assume homedir expansion
				vals[index] = escapingReplacer.Replace(vals[index])
			case requiresQuoting(vals[index]):
				vals[index] = fmt.Sprintf(`"%v"`, escapingQuotedReplacer.Replace(vals[index]))
			}
		} else {
			nospace = true
			val.Display = displayReplacer.Replace(val.Display)
			val.Description = displayReplacer.Replace(val.Description)
			if val.Description != "" {
				vals[index] = fmt.Sprintf("%v (%v)", val.Display, sanitizer.Replace(val.TrimmedDescription()))
			} else {
				vals[index] = val.Display
			}
		}
	}
	return fmt.Sprintf("%v\001%v", nospace, strings.Join(vals, "\n"))
}

func requiresQuoting(s string) bool {
	chars := " \t\r\n`" + `[]{}()<>;|$&:*#`
	chars += `'"`
	chars += os.Getenv("COMP_WORDBREAKS")
	chars += `\`
	return strings.ContainsAny(s, chars)

}
