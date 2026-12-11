package zsh

import (
	"fmt"
	"sort"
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

var quotingReplacer = strings.NewReplacer(
	`'`, `'\''`,
)

var quotingEscapingReplacer = strings.NewReplacer(
	`\`, `\\`,
	`"`, `\"`,
	`$`, `\$`,
	"`", "\\`",
)

var defaultReplacer = strings.NewReplacer(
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
	`~`, `\~`,
)

// additional replacement for use with `_describe` in shell script
var describeReplacer = strings.NewReplacer(
	`\`, `\\`,
	`:`, `\:`,
)

func quoteValue(s string) string {
	if strings.HasPrefix(s, "~/") || NamedDirectories.Matches(s) {
		return "~" + defaultReplacer.Replace(strings.TrimPrefix(s, "~")) // assume file path expansion
	}
	return defaultReplacer.Replace(s)
}

type state int

const (
	DEFAULT_STATE state = iota
	// Word starts with `"`.
	// Values end with `"` together with the space suffix, NoSuffix values keep the quote open.
	// Weirdly regardless whether there are additional quotes within the word.
	QUOTING_ESCAPING_STATE
	// Word starts with `'`.
	// Values end with `'` together with the space suffix, NoSuffix values keep the quote open.
	// Weirdly regardless whether there are additional quotes within the word.
	QUOTING_STATE
	// Word starts and ends with `"`.
	// Space suffix somehow ends up within the quotes.
	//    `"action"<TAB>`
	//    `"action "<CURSOR>`
	// Workaround for now is to force nospace.
	FULL_QUOTING_ESCAPING_STATE
	// Word starts and ends with `'`.
	// Space suffix somehow ends up within the quotes.
	//    `'action'<TAB>`
	//    `'action '<CURSOR>`
	// Workaround for now is to force nospace.
	FULL_QUOTING_STATE
)

// ActionRawValues formats values for zsh
func ActionRawValues(currentWord string, meta common.Meta, values common.RawValues) string {
	compline := env.Compline()
	ctx := shlex.Complete(compline, shlex.Zsh)
	state := DEFAULT_STATE
	raw := ctx.RawCurrentWord
	switch {
	case strings.HasPrefix(raw, `'`):
		// Word starts with `'` and either is a bare `'` or doesn't end with one.
		state = QUOTING_STATE
		if len(raw) > 1 && strings.HasSuffix(raw, `'`) {
			state = FULL_QUOTING_STATE
		}
	case strings.HasPrefix(raw, `"`):
		// Word starts with `"` and doesn't end with one.
		// Weirdly regardless whether there are additional quotes within the word.
		state = QUOTING_ESCAPING_STATE
		if len(raw) > 1 && strings.HasSuffix(raw, `"`) {
			state = FULL_QUOTING_ESCAPING_STATE
		}
	}

	noprefix := false
	tagGroup := make([]string, 0)
	values.EachTag(func(tag string, values common.RawValues) {
		for _, group := range groupByRemovableSuffix(values, meta, state) {
			vals := make([]string, len(group.values))
			displays := make([]string, len(group.values))
			for index, val := range group.values {
				value := sanitizer.Replace(val.Value)
				unstripped := value

				// A structural suffix is stripped from the value so that zsh
				// re-inserts it through `_describe -S <suffix>` and removes it
				// again when the user continues with a space.
				if group.suffix != "" {
					value = strings.TrimSuffix(value, group.suffix)
				}

				switch state {
				case QUOTING_ESCAPING_STATE:
					value = quotingEscapingReplacer.Replace(value)
					value = describeReplacer.Replace(value)
				case QUOTING_STATE:
					value = quotingReplacer.Replace(value)
					value = describeReplacer.Replace(value)
				case FULL_QUOTING_ESCAPING_STATE:
					value = quotingEscapingReplacer.Replace(value)
					value = describeReplacer.Replace(value)
				case FULL_QUOTING_STATE:
					value = quotingReplacer.Replace(value)
					value = describeReplacer.Replace(value)
				default:
					value = quoteValue(value)
					value = describeReplacer.Replace(value)
				}

				if !meta.Nospace.Matches(val.Value) && group.suffix == "" {
					switch state {
					case QUOTING_ESCAPING_STATE:
						value += `" `
					case QUOTING_STATE:
						value += `' `
					case FULL_QUOTING_ESCAPING_STATE, FULL_QUOTING_STATE: // nospace workaround
					default:
						value += " "
					}
				}

				display := sanitizer.Replace(val.Display)
				display = describeReplacer.Replace(display) // TODO check if this needs to be applied to description as well
				description := sanitizer.Replace(val.Description)

				vals[index] = value
				noprefix = noprefix || meta.NoPrefix.Matches(strings.TrimPrefix(unstripped, currentWord)) // TODO likely not correct at all times (e.g. when value gets quoted)

				if strings.TrimSpace(description) == "" {
					displays[index] = display
				} else {
					displays[index] = fmt.Sprintf("%v:%v", display, description)
				}
			}
			tagGroup = append(tagGroup, strings.Join([]string{tag, group.suffix, strings.Join(displays, "\n"), strings.Join(vals, "\n")}, "\003"))
		}
	})
	return fmt.Sprintf("%v\001%v\001%v\001%v\001", zstyles{values}.Format(), message{meta}.Format(), noprefix, strings.Join(tagGroup, "\002")+"\002")
}

// suffixGroup is a set of values sharing the same structural suffix which zsh
// inserts and removes through `_describe -S <suffix> -r ' '`.
type suffixGroup struct {
	suffix string
	values common.RawValues
}

// groupByRemovableSuffix partitions values by their structural suffix as
// declared through Meta.Removable. Values not ending in a declared character
// stay in the empty-suffix group and are rendered exactly as before. Grouping
// only applies in the unquoted state: in quoted states the value gains a
// closing quote, so re-inserting the structural suffix after it through `_describe -S`
// would place it outside the quotes (e.g. `foo'/`).
func groupByRemovableSuffix(values common.RawValues, meta common.Meta, state state) []suffixGroup {
	if state != DEFAULT_STATE || meta.Removable.Empty() {
		return []suffixGroup{{values: values}}
	}

	suffixes := make([]string, 0)
	groups := make(map[string]common.RawValues)
	suffixRunes := make(map[rune]string) // avoids a string conversion per matching value
	for _, val := range values {
		suffix := ""
		if r, size := utf8.DecodeLastRuneInString(val.Value); size > 0 && meta.Removable.Matches(val.Value) {
			if cached, ok := suffixRunes[r]; ok {
				suffix = cached
			} else {
				suffix = string(r)
				suffixRunes[r] = suffix
			}
		}
		if _, ok := groups[suffix]; !ok {
			suffixes = append(suffixes, suffix)
		}
		groups[suffix] = append(groups[suffix], val)
	}
	sort.Strings(suffixes)

	result := make([]suffixGroup, 0, len(suffixes))
	for _, suffix := range suffixes {
		result = append(result, suffixGroup{suffix: suffix, values: groups[suffix]})
	}
	return result
}
