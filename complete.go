package carapace

import (
	"os"
	"strings"

	"github.com/carapace-sh/carapace/internal/config"
	"github.com/carapace-sh/carapace/internal/env"
	"github.com/carapace-sh/carapace/internal/shell/bash"
	"github.com/carapace-sh/carapace/internal/shell/cmd_clink"
	"github.com/carapace-sh/carapace/internal/shell/compline"
	"github.com/carapace-sh/carapace/internal/shell/nushell"
	"github.com/carapace-sh/carapace/internal/state"
	"github.com/carapace-sh/carapace/pkg/ps"
	"github.com/spf13/cobra"
)

func complete(cmd *cobra.Command, args []string) (string, error) {
	go state.Prune()

	if len(args) > 0 {
		if _, ok := bash.CompLine(); ok {
			// bash passes the command line through `COMP_LINE` instead of arguments
			LOG.Printf("COMP_LINE is %#v", os.Getenv("COMP_LINE"))
			LOG.Printf("COMP_POINT is %#v", os.Getenv("COMP_POINT"))
			LOG.Printf("COMP_WORDBREAKS is %#v", os.Getenv("COMP_WORDBREAKS"))
			var err error
			args, err = bash.Patch(args) // handle redirects
			LOG.Printf("patching args to %#v", args)
			if err != nil {
				context := NewContext(args...)
				if _, ok := err.(bash.RedirectError); ok {
					LOG.Printf("completing redirect target for %#v", args)
					return ActionFiles().Invoke(context).value(args[0], args[len(args)-1]), nil
				}
				return ActionMessage(err.Error()).Invoke(context).value(args[0], args[len(args)-1]), nil
			}
		} else if _, ok := env.LookupCompline(); ok {
			// these shells pass the command line through `CARAPACE_COMPLINE` instead of
			// arguments; the shell argument only selects the output format and might
			// differ from the calling shell, so patch based on the latter
			shell := env.Shell() // `CARAPACE_SHELL` overrides the assumed calling shell
			if shell == "" {
				shell = args[0]
			}
			args = compline.Patch(args, shell)
			LOG.Printf("patching args to %#v", args)
		}
	}

	// reveal the hidden `_carapace` command when the current word starts with an underscore
	if len(args) > 2 && strings.HasPrefix(args[2], "_") {
		for _, sub := range cmd.Commands() {
			if sub.Name() == "_carapace" {
				sub.Hidden = false
			}
		}
	}

	switch len(args) {
	case 0:
		return Gen(cmd).Snippet(ps.DetermineShell())
	case 1:
		if compline, ok := env.LookupCompline(); ok {
			// the command line was passed through `CARAPACE_COMPLINE` but could not be lexed
			LOG.Printf("command line could not be lexed: %#v", compline)
			return ActionValues().Invoke(NewContext()).value(args[0], ""), nil
		}
		return Gen(cmd).Snippet(args[0])
	default:
		initHelpCompletion(cmd)

		switch args[0] {
		case "nushell":
			args = nushell.Patch(args) // handle open quotes
			LOG.Printf("patching args to %#v", args)
		case "cmd-clink":
			var err error
			args, err = cmd_clink.Patch(args)
			LOG.Printf("patching args to %#v", args)
			if err != nil {
				context := NewContext(args...)
				return ActionMessage(err.Error()).Invoke(context).value(args[0], args[len(args)-1]), nil
			}
		}

		action, context := traverse(cmd, args[2:])
		if err := config.Load(); err != nil {
			action = ActionMessage("failed to load config: " + err.Error())
		}
		return action.Invoke(context).value(args[0], args[len(args)-1]), nil
	}
}
