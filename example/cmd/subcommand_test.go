package cmd

import (
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/sandbox"
)

func TestSubcommand(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		s.Env("CARAPACE_HIDDEN", "")
		s.Run("subcommand", "").
			Expect(carapace.Batch(
				carapace.ActionValuesDescribed(
					"a1", "subcommand with alias",
					"a2", "subcommand with alias",
					"alias", "subcommand with alias",
				).Tag("other commands"),
				carapace.ActionValuesDescribed(
					"group", "subcommand with group",
				).Tag("group commands").Style("blue"),
			).ToA())

		s.Env("CARAPACE_HIDDEN", "hidden")
		s.Run("subcommand", "").
			Expect(carapace.Batch(
				carapace.ActionValuesDescribed(
					"a1", "subcommand with alias",
					"a2", "subcommand with alias",
					"alias", "subcommand with alias",
					"hidden", "hidden subcommand",
				).Tag("other commands"),
				carapace.ActionValuesDescribed(
					"group", "subcommand with group",
				).Tag("group commands").Style("blue"),
			).ToA())

		s.Env("CARAPACE_HIDDEN", "hidden,carapace")
		s.Run("subcommand", "").
			Expect(carapace.Batch(
				carapace.ActionValuesDescribed(
					"a1", "subcommand with alias",
					"a2", "subcommand with alias",
					"alias", "subcommand with alias",
					"hidden", "hidden subcommand",
					"_carapace", "",
				).Tag("other commands"),
				carapace.ActionValuesDescribed(
					"group", "subcommand with group",
				).Tag("group commands").Style("blue"),
			).ToA())

		s.Env("CARAPACE_HIDDEN", "carapace")
		s.Run("subcommand", "").
			Expect(carapace.Batch(
				carapace.ActionValuesDescribed(
					"a1", "subcommand with alias",
					"a2", "subcommand with alias",
					"alias", "subcommand with alias",
					"_carapace", "",
				).Tag("other commands"),
				carapace.ActionValuesDescribed(
					"group", "subcommand with group",
				).Tag("group commands").Style("blue"),
			).ToA())
	})
}

// a subcommand is only matched as first positional, mirroring cobra's Find
// behavior (carapace-bin#4041: `docker buildx build` re-entered `docker build`
// since the unknown `buildx` was skipped to match `build`)
func TestSubcommandAfterPositional(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace/example")(func(s *sandbox.Sandbox) {
		s.Run("unknown", "action", "").
			Expect(carapace.ActionValues()) // no match: `action` is not a subcommand of a positional

		s.Run("unknown", "unknown", "action", "").
			Expect(carapace.ActionValues())

		// flags and flag arguments don't block subcommand matching
		s.Run("--unknown", "action", "").
			Expect(carapace.ActionMessage("unknown flag: --unknown")) // flag parsing still applies when recursing

		s.Run("--chdir", ".", "action", "").
			Expect(carapace.ActionValues("embeddedP1", "embeddedPositional1").
				Usage("action [pos1] [pos2] [--] [dashAny]..."))
	})
}
