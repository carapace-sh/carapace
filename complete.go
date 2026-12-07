package carapace

import (
	"os"
	"strings"

	"github.com/carapace-sh/carapace/internal/config"
	"github.com/carapace-sh/carapace/internal/env"
	"github.com/carapace-sh/carapace/internal/shell/bash"
	"github.com/carapace-sh/carapace/internal/shell/bash_ble"
	"github.com/carapace-sh/carapace/internal/shell/cmd_clink"
	"github.com/carapace-sh/carapace/internal/shell/fish"
	"github.com/carapace-sh/carapace/internal/shell/nushell"
	"github.com/carapace-sh/carapace/internal/shell/oil"
	"github.com/carapace-sh/carapace/internal/shell/powershell"
	"github.com/carapace-sh/carapace/internal/shell/tcsh"
	"github.com/carapace-sh/carapace/internal/shell/xonsh"
	"github.com/carapace-sh/carapace/internal/shell/zsh"
	"github.com/carapace-sh/carapace/pkg/ps"
	"github.com/spf13/cobra"
)

func complete(cmd *cobra.Command, args []string) (string, error) {
	if len(args) > 0 {
		switch args[0] {
		case "zsh":
			// zsh passes the command line through `CARAPACE_COMPLINE` instead of arguments
			if env.Compline() != "" {
				patched := zsh.Patch(args)
				LOG.Printf("patching args to %#v", patched)
				args = patched
			}
		case "bash":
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
		case "bash-ble", "fish", "oil", "powershell", "tcsh", "xonsh":
			// these shells pass the command line through `CARAPACE_COMPLINE` instead of arguments
			if env.Compline() != "" {
				var patched []string
				switch args[0] {
				case "bash-ble":
					patched = bash_ble.Patch(args)
				case "fish":
					patched = fish.Patch(args)
				case "oil":
					patched = oil.Patch(args)
				case "powershell":
					patched = powershell.Patch(args)
				case "tcsh":
					patched = tcsh.Patch(args)
				case "xonsh":
					patched = xonsh.Patch(args)
				}
				LOG.Printf("patching args to %#v", patched)
				args = patched
			}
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
		if env.Compline() != "" {
			// the command line was passed through `CARAPACE_COMPLINE` but could not be lexed
			LOG.Printf("command line could not be lexed: %#v", env.Compline())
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
