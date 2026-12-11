package cmd

import (
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/carapace-sh/carapace/pkg/style"
)

func TestFlagOptarg(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		// OptargDelimiter disabled: attached values are completed directly
		s.Run("flag", "optarg", "-a").
			Expect(carapace.ActionValues("a1", "a2", "a3").Prefix("-a").Usage("OptargDelimiter disabled (attached)"))

		s.Run("flag", "optarg", "-a1").
			Expect(carapace.ActionValues("a1").Prefix("-a").Usage("OptargDelimiter disabled (attached)"))

		// default OptargDelimiter '=': shorthand chains are completed instead
		s.Run("flag", "optarg", "-d").
			Expect(carapace.Batch(
				carapace.ActionValuesDescribed(
					"a", "OptargDelimiter disabled (attached)",
					"h", "help for optarg",
					"p", "Help message for persistentFlag",
				).Prefix("-d").
					Tag("shorthand flags").
					StyleF(func(s string, sc style.Context) string {
						switch s {
						case "-da", "-dp":
							return style.Yellow
						default:
							return ""
						}
					}),
			).ToA().
				NoSuffix('a', 'h', 'p'))

		// default OptargDelimiter '=': values are completed delimited
		s.Run("flag", "optarg", "-d=").
			Expect(carapace.ActionValues("d1", "d2", "d3").Prefix("-d=").Usage("OptargDelimiter '=' (default)"))
	})
}
