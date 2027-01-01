package carapace

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/cache"
	"github.com/carapace-sh/carapace/internal/common"
	"github.com/carapace-sh/carapace/pkg/cache/key"
	"github.com/carapace-sh/carapace/pkg/match"
	"github.com/carapace-sh/carapace/pkg/style"
	pkgtraverse "github.com/carapace-sh/carapace/pkg/traverse"
	"github.com/carapace-sh/carapace/pkg/uid"
)

// Action indicates how to complete a flag or positional argument.
type Action struct {
	meta      common.Meta
	rawValues common.RawValues
	callback  CompletionCallback
}

// ActionMap maps Actions to an identifier.
type ActionMap map[string]Action

// CompletionCallback is executed during completion of associated flag or positional argument.
type CompletionCallback func(c Context) Action

// Cache cashes values of a CompletionCallback for given duration and keys.
func (a Action) Cache(timeout time.Duration, keys ...key.Key) Action {
	if a.callback != nil { // only relevant for callback actions
		cachedCallback := a.callback
		_, file, line, _ := runtime.Caller(1) // generate uid from wherever Cache() was called
		a.callback = func(c Context) Action {
			cacheFile, err := cache.File(file, line, keys...)
			if err != nil {
				return cachedCallback(c)
			}

			if cached, err := cache.LoadE(cacheFile, timeout); err == nil {
				return Action{meta: cached.Meta, rawValues: cached.Values}
			}

			invokedAction := (Action{callback: cachedCallback}).Invoke(c)
			if invokedAction.action.meta.Messages.IsEmpty() {
				if cacheFile, err := cache.File(file, line, keys...); err == nil { // regenerate as cache keys might have changed due to invocation
					_ = cache.WriteE(cacheFile, invokedAction.export())
				}
			}
			return invokedAction.ToA()
		}
	}
	return a
}

// Chdir changes the current working directory to the named directory for the duration of invocation.
func (a Action) Chdir(dir string) Action {
	return ActionCallback(func(c Context) Action {
		abs, err := c.Abs(dir)
		if err != nil {
			return ActionMessage(err.Error())
		}
		if info, err := os.Stat(abs); err != nil {
			return ActionMessage(err.Error())
		} else if !info.IsDir() {
			return ActionMessage("not a directory: %v", abs)
		}
		c.Dir = abs
		return a.Invoke(c).ToA()
	})
}

// ChdirF is like Chdir but uses a function.
func (a Action) ChdirF(f func(tc pkgtraverse.Context) (string, error)) Action {
	return ActionCallback(func(c Context) Action {
		newDir, err := f(c)
		if err != nil {
			return ActionMessage(err.Error())
		}
		return a.Chdir(newDir)
	})
}

// Filter filters given values.
//
//	carapace.ActionValues("A", "B", "C").Filter("B") // ["A", "C"]
func (a Action) Filter(values ...string) Action {
	return ActionCallback(func(c Context) Action {
		return a.Invoke(c).Filter(values...).ToA()
	})
}

// FilterArgs filters Context.Args.
func (a Action) FilterArgs() Action {
	return ActionCallback(func(c Context) Action {
		return a.Filter(c.Args...)
	})
}

// FilterArgs filters Context.Parts.
func (a Action) FilterParts() Action {
	return ActionCallback(func(c Context) Action {
		return a.Filter(c.Parts...)
	})
}

// Invoke executes the callback of an action if it exists (supports nesting).
func (a Action) Invoke(c Context) InvokedAction {
	if c.Args == nil {
		c.Args = []string{}
	}
	if c.Env == nil {
		c.Env = []string{}
	}
	if c.Parts == nil {
		c.Parts = []string{}
	}

	if a.rawValues == nil && a.callback != nil {
		result := a.callback(c).Invoke(c)
		result.action.meta.Merge(a.meta)
		return result
	}
	return InvokedAction{a}
}

// List wraps the Action in an ActionMultiParts with given divider.
func (a Action) List(divider string) Action {
	return ActionMultiParts(divider, func(c Context) Action {
		return a.Invoke(c).ToA().NoSuffix()
	})
}

// MultiParts splits values of an Action by given dividers and completes each segment separately.
func (a Action) MultiParts(dividers ...string) Action {
	return ActionCallback(func(c Context) Action {
		return a.Invoke(c).ToMultiPartsA(dividers...)
	})
}

// MultiPartsP is like MultiParts but with placeholders.
func (a Action) MultiPartsP(delimiter string, pattern string, f func(placeholder string, matches map[string]string) Action) Action {
	return ActionCallback(func(c Context) Action {
		invoked := a.Invoke(c)

		return ActionMultiParts(delimiter, func(c Context) Action {
			rPlaceholder := regexp.MustCompile(pattern)
			matchedData := make(map[string]string)
			matchedSegments := make(map[string]common.RawValue)
			staticMatches := make(map[int]bool)

		path:
			for index, value := range invoked.action.rawValues {
				segments := strings.Split(value.Value, delimiter)
			segment:
				for index, segment := range segments {
					if index > len(c.Parts)-1 {
						break segment
					} else {
						if segment != c.Parts[index] {
							if !rPlaceholder.MatchString(segment) {
								continue path // skip this path as it doesn't match and is not a placeholder
							} else {
								matchedData[segment] = c.Parts[index] // store entered data for placeholder (overwrite if duplicate)
							}
						} else {
							staticMatches[index] = true // static segment matches so placeholders should be ignored for this index
						}
					}
				}

				if len(segments) < len(c.Parts)+1 {
					continue path // skip path as it is shorter than what was entered (must be after staticMatches being set)
				}

				for key := range staticMatches {
					if segments[key] != c.Parts[key] {
						continue path // skip this path as it has a placeholder where a static segment was matched
					}
				}

				// store segment as path matched so far and this is currently being completed
				if len(segments) == (len(c.Parts) + 1) {
					matchedSegments[segments[len(c.Parts)]] = invoked.action.rawValues[index]
				} else {
					matchedSegments[segments[len(c.Parts)]+delimiter] = common.RawValue{}
				}
			}

			actions := make([]Action, 0, len(matchedSegments))
			for key, value := range matchedSegments {
				if trimmedKey := strings.TrimSuffix(key, delimiter); rPlaceholder.MatchString(trimmedKey) {
					suffix := ""
					if strings.HasSuffix(key, delimiter) {
						suffix = delimiter
					}
					actions = append(actions, ActionCallback(func(c Context) Action {
						invoked := f(trimmedKey, matchedData).Invoke(c).Suffix(suffix)
						for index := range invoked.action.rawValues {
							invoked.action.rawValues[index].Display += suffix
						}
						return invoked.ToA()
					}))
				} else {
					actions = append(actions, ActionCallback(func(c Context) Action {
						return Action{rawValues: []common.RawValue{{
							Value:       key,
							Display:     key,
							Description: value.Description,
							Style:       value.Style,
							Tag:         value.Tag,
							Uid:         value.Uid,
						}}}
					}))
				}
			}

			a := Batch(actions...).ToA()
			a.meta.Merge(invoked.action.meta)
			return a
		})
	})
}

// NoSuffix disables the space suffix appended by the shell for values
// ending in given characters (or all if none are given).
//
//	carapace.ActionValues("one,", "two/", "three").NoSuffix(',', '/')
func (a Action) NoSuffix(suffixes ...rune) Action {
	return ActionCallback(func(c Context) Action {
		if len(suffixes) == 0 {
			a.meta.Nospace.Add('*')
		}
		a.meta.Nospace.Add(suffixes...)
		return a
	})
}

// NoSpace disables the space suffix appended by the shell for values
// ending in given characters (or all if none are given).
//
// Deprecated: use [Action.NoSuffix] instead.
func (a Action) NoSpace(suffixes ...rune) Action {
	return a.NoSuffix(suffixes...)
}

// Removable marks the trailing character of matching values as structural,
// i.e. part of the value's syntax rather than its content (e.g. the `/` of a
// directory or the `=` of an optarg), so shells with native support may insert
// and remove it through their own mechanism instead of baking it into the
// value. Values of shells without support keep the current behavior. Implies
// NoSuffix for the given characters.
//
// Only single structural characters are accepted: there is no wildcard
// semantics here, as a value's structural suffix is specific to the value
// itself. The wildcard rune `*` and control characters are ignored.
//
//	carapace.ActionValues("user@", "other").Removable('@')
func (a Action) Removable(suffixes ...rune) Action {
	return ActionCallback(func(c Context) Action {
		for _, suffix := range suffixes {
			if suffix == '*' || unicode.IsControl(suffix) {
				continue
			}
			a.meta.Nospace.Add(suffix)
			a.meta.Removable.Add(suffix)
		}
		return a
	})
}

// NoPrefix prevents common prefix insertion for given prefixes (or all if none are given).
func (a Action) NoPrefix(prefixes ...rune) Action {
	return ActionCallback(func(c Context) Action {
		if len(prefixes) == 0 {
			a.meta.NoPrefix.Add('*')
		}
		a.meta.NoPrefix.Add(prefixes...)
		return a
	})
}

// Prefix adds a prefix to values (only the ones inserted, not the display values).
//
//	carapace.ActionValues("melon", "drop", "fall").Prefix("water")
func (a Action) Prefix(prefix string) Action {
	return ActionCallback(func(c Context) Action {
		switch {
		case match.HasPrefix(c.Value, prefix):
			c.Value = match.TrimPrefix(c.Value, prefix)
		case match.HasPrefix(prefix, c.Value):
			c.Value = ""
		default:
			// no value can match the prefix, but messages and usage of the
			// wrapped action should still be shown
			invoked := a.Invoke(c)
			invoked.action.rawValues = nil
			return invoked.ToA()
		}
		return a.Invoke(c).Prefix(prefix).ToA()
	})
}

// Retain retains given values.
//
//	carapace.ActionValues("A", "B", "C").Retain("A", "C") // ["A", "C"]
func (a Action) Retain(values ...string) Action {
	return ActionCallback(func(c Context) Action {
		return a.Invoke(c).Retain(values...).ToA()
	})
}

// Shift shifts positional arguments left `n` times.
func (a Action) Shift(n int) Action {
	return ActionCallback(func(c Context) Action {
		switch {
		case n < 0:
			return ActionMessage("invalid argument [ActionShift]: %v", n)
		case len(c.Args) < n:
			c.Args = []string{}
		default:
			c.Args = c.Args[n:]
		}
		return a.Invoke(c).ToA()
	})
}

// Split splits `Context.Value` lexicographically and replaces `Context.Args` with the tokens.
// The optional format is a shlex.Format name ("", "bash", "zsh", ...); omitting it uses the default.
func (a Action) Split(formats ...shlex.Format) Action {
	return a.split(false, formats...)
}

// SplitP is like Split but supports pipelines.
func (a Action) SplitP(formats ...shlex.Format) Action {
	return a.split(true, formats...)
}

func (a Action) split(pipelines bool, formats ...shlex.Format) Action {
	if len(formats) > 1 {
		return ActionMessage("expected at most one format, got %v", len(formats))
	}

	format := shlex.Default
	if len(formats) == 1 {
		format = formats[0]
	}

	return ActionCallback(func(c Context) Action {
		action := a
		ctx := shlex.Complete(c.Value, format)

		var context Context
		if pipelines {
			context = NewContext(ctx.Words...)
		} else {
			context = NewContext(ctx.Tokens.Words().Strings()...)
		}

		originalValue := c.Value
		runes := []rune(originalValue)
		prefixOf := func(offset int) string { return string(runes[:offset]) } // Span offsets are rune-based
		prefix := prefixOf(ctx.Span.Start)
		c.Args = context.Args
		c.Parts = []string{}
		c.Value = context.Value

		if pipelines && ctx.IsRedirect {
			LOG.Printf("completing files for redirect arg %#v", ctx.CurrentWord)
			c.Value = ctx.CurrentWord
			action = ActionFiles()
		}

		var variable *shlex.Variable
		if ctx.Variable != nil {
			variable = ctx.Variable
			LOG.Printf("completing variable %#v", variable.Name)
			prefix = prefixOf(variable.Span().Start)
			c.Value = variable.Name
			action = ActionCallback(func(c Context) Action {
				names := make([]string, 0)
				for _, env := range c.Env {
					if name := strings.SplitN(env, "=", 2)[0]; strings.HasPrefix(name, variable.Name) {
						names = append(names, name)
					}
				}
				return ActionValues(names...)
			})
		}

		invoked := action.Invoke(c)
		for index, value := range invoked.action.rawValues {
			if variable != nil {
				invoked.action.rawValues[index].Value = variable.Insert(value.Value)
			} else {
				if !invoked.action.meta.Nospace.Matches(value.Value) || strings.Contains(value.Value, " ") {
					invoked.action.rawValues[index].Value = ctx.Quote(value.Value)
				}
				if !invoked.action.meta.Nospace.Matches(value.Value) {
					invoked.action.rawValues[index].Value += " "
				}
			}
		}
		return invoked.Prefix(prefix).ToA().NoSuffix()
	})
}

// Style sets the style.
//
//	ActionValues("yes").Style(style.Green)
//	ActionValues("no").Style(style.Red)
func (a Action) Style(s string) Action {
	return a.StyleF(func(_ string, _ style.Context) string {
		return s
	})
}

// Style sets the style using a function.
//
//	ActionValues("dir/", "test.txt").StyleF(style.ForPathExt)
//	ActionValues("true", "false").StyleF(style.ForKeyword)
func (a Action) StyleF(f func(s string, sc style.Context) string) Action {
	return ActionCallback(func(c Context) Action {
		invoked := a.Invoke(c)
		for index, v := range invoked.action.rawValues {
			invoked.action.rawValues[index].Style = f(v.Value, c)
		}
		return invoked.ToA()
	})
}

// Style sets the style using a reference.
//
//	ActionValues("value").StyleR(&style.Carapace.Value)
//	ActionValues("description").StyleR(&style.Carapace.Value)
func (a Action) StyleR(s *string) Action {
	return ActionCallback(func(c Context) Action {
		if s != nil {
			return a.Style(*s)
		}
		return a
	})
}

// Suffix adds a suffx to values (only the ones inserted, not the display values).
//
//	carapace.ActionValues("apple", "melon", "orange").Suffix("juice")
func (a Action) Suffix(suffix string) Action {
	return ActionCallback(func(c Context) Action {
		return a.Invoke(c).Suffix(suffix).ToA()
	})
}

// Quote quotes values as double-quoted string literals.
//
//	carapace.ActionValues(`say "hi"`).Quote()
func (a Action) Quote() Action {
	return ActionCallback(func(c Context) Action {
		return a.Invoke(c).Quote().ToA()
	})
}

// Escape escapes values so they can be embedded in a double-quoted string
// literal without adding surrounding quotes.
//
//	carapace.ActionValues(`say "hi"`).Escape()
func (a Action) Escape() Action {
	return ActionCallback(func(c Context) Action {
		return a.Invoke(c).Escape().ToA()
	})
}

// Suppress suppresses specific error messages using regular expressions.
func (a Action) Suppress(expr ...string) Action {
	return ActionCallback(func(c Context) Action {
		invoked := a.Invoke(c)
		if err := invoked.action.meta.Messages.Suppress(expr...); err != nil {
			return ActionMessage(err.Error())
		}
		return invoked.ToA()
	})
}

// Tag sets the tag.
//
//	ActionValues("192.168.1.1", "127.0.0.1").Tag("interfaces").
func (a Action) Tag(tag string) Action {
	return a.TagF(func(value string) string {
		return tag
	})
}

// Tag sets the tag using a function.
//
//	ActionValues("192.168.1.1", "127.0.0.1").TagF(func(value string) string {
//		return "interfaces"
//	})
func (a Action) TagF(f func(s string) string) Action {
	return ActionCallback(func(c Context) Action {
		invoked := a.Invoke(c)
		for index, v := range invoked.action.rawValues {
			invoked.action.rawValues[index].Tag = f(v.Value)
		}
		return invoked.ToA()
	})
}

// Timeout sets the maximum duration an Action may take to invoke.
//
//	carapace.ActionCallback(func(c carapace.Context) carapace.Action {
//		time.Sleep(2*time.Second)
//		return carapace.ActionValues("done")
//	}).Timeout(1*time.Second, carapace.ActionMessage("timeout exceeded"))
func (a Action) Timeout(d time.Duration, alternative Action) Action {
	return ActionCallback(func(c Context) Action {
		currentChannel := make(chan string, 1)

		var result InvokedAction
		go func() {
			result = a.Invoke(c)
			currentChannel <- ""
		}()

		select {
		case <-currentChannel:
		case <-time.After(d):
			return alternative
		}
		return result.ToA()
	})
}

// Unique ensures the Action only contains unique values.
func (a Action) Unique() Action {
	return ActionCallback(func(c Context) Action {
		invoked := a.Invoke(c)
		invoked.action.rawValues = invoked.action.rawValues.Unique()
		return invoked.ToA()
	})
}

// UniqueList wraps the Action in an ActionMultiParts with given divider.
func (a Action) UniqueList(divider string) Action {
	return ActionMultiParts(divider, func(c Context) Action {
		return a.FilterParts().NoSuffix()
	})
}

// UniqueListF is like UniqueList but uses a function to transform values before filtering.
func (a Action) UniqueListF(divider string, f func(s string) string) Action {
	return ActionMultiParts(divider, func(c Context) Action {
		for i := range c.Parts {
			c.Parts[i] = f(c.Parts[i])
		}
		return a.Filter(c.Parts...).NoSuffix()
	})
}

// Unless skips invocation if given condition is true.
func (a Action) Unless(condition bool) Action {
	return ActionCallback(func(c Context) Action {
		if condition {
			return ActionValues()
		}
		return a
	})
}

// UnlessF skips invocation if given condition returns true.
func (a Action) UnlessF(condition func(c Context) bool) Action {
	return ActionCallback(func(c Context) Action {
		if condition(c) {
			return ActionValues()
		}
		return a
	})
}

// Uid TODO experimental
func (a Action) Uid(scheme, host string, opts ...string) Action {
	return a.UidF(uid.UidF(scheme, host, opts...))
}

// UidF TODO experimental
func (a Action) UidF(f func(s string, uc uid.Context) (*url.URL, error)) Action {
	return ActionCallback(func(c Context) Action {
		return a.Invoke(c).UidF(func(s string) (*url.URL, error) {
			return f(s, c)
		}).ToA()
	})
}

// Usage sets the usage.
func (a Action) Usage(usage string, args ...any) Action {
	return a.UsageF(func() string {
		if len(args) == 0 {
			return usage
		}
		return func(u string, a ...any) string { // avoids failed inferred printf check: non-constant format string
			return fmt.Sprintf(u, a...)
		}(usage, args...)
	})
}

// Usage sets the usage using a function.
func (a Action) UsageF(f func() string) Action {
	return ActionCallback(func(c Context) Action {
		if usage := f(); usage != "" {
			a.meta.Usage = usage
		}
		return a
	})
}

// Query TODO experimental
func (a Action) Query(scheme, host, path string, opts ...string) Action {
	return ActionCallback(func(c Context) Action {
		if length := len(opts); length%2 != 0 {
			return ActionMessage("invalid amount of arguments [Query]: %v", length)
		}

		query := url.URL{
			Scheme: scheme,
			Host:   url.PathEscape(host),
			Path:   uid.PathEscape(path),
		}
		if len(opts) > 0 {
			values := query.Query()
			for i := 0; i < len(opts); i += 2 {
				if opts[i+1] != "" { // implicitly skip empty values
					values.Set(opts[i], opts[i+1])
				}
			}
			if c.Value != "" {
				values.Set("C_VALUE", c.Value)
			}
			query.RawQuery = values.Encode()
		}
		a.meta.Queries.Add(query.String())
		return a
	})
}

// QueryF TODO experimental
func (a Action) QueryF(f func(s string, uc uid.Context) (*url.URL, error)) Action { // TODO remove the string
	return ActionCallback(func(c Context) Action {
		query, err := f("", c) // TODO string parameter from uid isn't really needed here
		if err != nil {
			return ActionMessage(err.Error())
		}

		if c.Value != "" {
			values := query.Query()
			values.Set("C_VALUE", c.Value)
			query.RawQuery = values.Encode()
		}

		a.meta.Queries.Add(query.String())
		return a
	})
}
