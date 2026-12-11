package cmd

import (
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/carapace-sh/carapace/pkg/style"
)

func TestShorthandChain(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		s.Run("chain", "-b").
			Expect(carapace.ActionStyledValues(
				"c", style.Default,
				"o", style.Yellow,
				"v", style.Blue,
			).Prefix("-b").
				NoSuffix('c', 'o').
				Tag("shorthand flags"))

		s.Run("chain", "-bc").
			Expect(carapace.ActionStyledValues(
				"c", style.Default,
				"o", style.Yellow,
				"v", style.Blue,
			).Prefix("-bc").
				NoSuffix('c', 'o').
				Tag("shorthand flags"))

		s.Run("chain", "-bcc").
			Expect(carapace.ActionStyledValues(
				"c", style.Default,
				"o", style.Yellow,
				"v", style.Blue,
			).Prefix("-bcc").
				NoSuffix('c', 'o').
				Tag("shorthand flags"))

		s.Run("chain", "-bcco").
			Expect(carapace.ActionStyledValues(
				"c", style.Default,
				"v", style.Blue,
			).Prefix("-bcco").
				NoSuffix('c').
				Tag("shorthand flags"))

		s.Run("chain", "-bcco", "").
			Expect(carapace.ActionValues(
				"p1",
				"positional1",
			))

		s.Run("chain", "-bcco=").
			Expect(carapace.ActionValues(
				"opt1",
				"opt2",
			).Prefix("-bcco="))

		s.Run("chain", "-bccv", "").
			Expect(carapace.ActionValues(
				"val1",
				"val2",
			))

		s.Run("chain", "-bccv=").
			Expect(carapace.ActionValues(
				"val1",
				"val2",
			).Prefix("-bccv="))

		s.Run("chain", "-bccv", "val1", "-c").
			Expect(carapace.ActionStyledValues(
				"c", style.Default,
				"o", style.Yellow,
			).Prefix("-c").
				NoSuffix('c', 'o').
				Tag("shorthand flags"))
	})
}
