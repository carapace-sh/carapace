package tcsh

import (
	"fmt"
	"os"
	"strings"

	"github.com/carapace-sh/carapace/internal/common"
)

var sanitizer = strings.NewReplacer(
	"\n", ``,
	"\r", ``,
	"\t", ``,
)

var quoter = strings.NewReplacer(
	`&`, `\&`,
	`<`, `\<`,
	`>`, `\>`,
	"`", "\\`",
	`'`, `\'`,
	`"`, `\"`,
	`{`, ``, // TODO seems escaping is not working
	`}`, ``, // TODO seems escaping is not working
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
	`\`, `\\`,
)

// ActionRawValues formats values for tcsh.
func ActionRawValues(currentWord string, meta common.Meta, values common.RawValues) string {
	lastSegment := currentWord // last segment of currentWord split by COMP_WORDBREAKS

	for _, r := range values {
		// TODO optimize
		if wordbreaks, ok := os.LookupEnv("COMP_WORDBREAKS"); ok {
			wordbreaks = strings.ReplaceAll(wordbreaks, " ", "")
			if index := strings.LastIndexAny(currentWord, wordbreaks); index != -1 {
				r.Value = strings.TrimPrefix(r.Value, currentWord[:index+1])
				lastSegment = currentWord[index+1:]
			}
		}
	}

	if len(values) > 1 && values.CommonDisplayPrefix() != "" {
		// When all display values have the same prefix tcsh will insert it as partial completion (which skips prefixes/formatting).
		if valuePrefix := values.CommonValuePrefix(); lastSegment != valuePrefix {
			// replace values with common value prefix (`\001` is removed in snippet and compopt nospace will be set)
			values = common.RawValuesFrom(values.CommonValuePrefix()) // TODO nospaceIndicator
		} else {
			// prevent insertion of partial display values by prefixing one with space
			values[0].Display = " " + values[0].Display
		}
	}

	vals := make([]string, len(values))
	for index, val := range values {
		if len(values) == 1 {
			vals[index] = quoter.Replace(sanitizer.Replace(val.Value))
		} else {
			if val.Description != "" {
				// TODO seems actual value needs to be used or it won't be shown if the prefix doesn't match
				vals[index] = fmt.Sprintf("%v_(%v)", quoter.Replace(sanitizer.Replace(val.Value)), quoter.Replace(strings.ReplaceAll(sanitizer.Replace(val.TrimmedDescription()), " ", "_")))
			} else {
				vals[index] = quoter.Replace(sanitizer.Replace(val.Value))
			}
		}
	}
	return strings.Join(vals, "\n")
}
