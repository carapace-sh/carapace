package xonsh

import (
	"fmt"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	cstate "github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/uid"
	"github.com/spf13/cobra"
)

// stateKwargs returns the state fragment selected by CARAPACE_STATE
// (embedded into the completer function so it is captured on every
// completion) and the keyword argument passing its path variable to
// the invocation.
func stateKwargs() (string, string) {
	fragment, err := cstate.SetupSelected("xonsh")
	if err != nil || fragment == "" {
		return "", ""
	}
	return fragment, ", CARAPACE_STATE_DIR=carapace_state"
}

// Snippet creates the xonsh completion script.
func Snippet(cmd *cobra.Command) string {
	return SnippetSingle(cmd.Name(), false)
}

// SnippetMulti creates a multi-completer xonsh completion script.
func SnippetMulti(names []string, defaultName string, snippetFuncs string) string {
	fragment, stateKwarg := stateKwargs()
	complete := make([]string, 0, len(names))
	for _, name := range names {
		complete = append(complete, fmt.Sprintf("'%v'", shlex.Escape(name, shlex.Xonsh)))
	}
	return fmt.Sprintf(`%[5]vfrom xonsh.completers.completer import add_one_completer
from xonsh.completers.tools import contextual_command_completer

@contextual_command_completer
def _%[1]v_completer(context):
    """carapace multi-completer"""
    if context.command not in [%[3]v]:
        return

%[7]v    from json import loads
    from xonsh.completers.tools import sub_proc_get_output, RichCompletion

    output, _ = sub_proc_get_output(
        '%[2]v', context.command, '_carapace', 'xonsh',
        CARAPACE_COMPLINE=context.words_before_cursor + " " + context.raw_prefix%[6]v,
    )

    try:
        result = {RichCompletion(c["Value"], display=c["Display"], description=c["Description"], prefix_len=len(context.raw_prefix), append_closing_quote=False, style=c["Style"]) for c in loads(output)}
    except:
        result = {}
    if len(result) == 0:
        raise StopIteration
    return result

add_one_completer('%[1]v', _%[1]v_completer, 'start')
`, strings.ReplaceAll(defaultName, "-", "__"), shlex.Escape(uid.Executable(), shlex.Xonsh), strings.Join(complete, ", "), "", snippetFuncs, stateKwarg, cstate.Indent(strings.TrimRight(fragment, "\n"), "    ")+"\n")
}

// SnippetSingle creates a single-command xonsh completion script.
// When explicitCommand is true, the command name is included in the invocation
// (for multi-completer subcommands). When false, the executable is invoked
// without an explicit command (standalone mode).
func SnippetSingle(command string, explicitCommand bool) string {
	fragment, stateKwarg := stateKwargs()
	functionName := strings.ReplaceAll(command, "-", "__")

	invocation := fmt.Sprintf("'%v', '_carapace', 'xonsh'", shlex.Escape(uid.Executable(), shlex.Xonsh))
	if explicitCommand {
		invocation = fmt.Sprintf("'%v', '%v', '_carapace', 'xonsh'", shlex.Escape(uid.Executable(), shlex.Xonsh), shlex.Escape(command, shlex.Xonsh))
	}

	return fmt.Sprintf(`from xonsh.completers.completer import add_one_completer
from xonsh.completers.tools import contextual_command_completer

@contextual_command_completer
def _%v_completer(context):
    """carapace completer for %v"""
    if context.completing_command('%v'):
%v
        from json import loads
        from xonsh.completers.tools import sub_proc_get_output, RichCompletion

        output, _ = sub_proc_get_output(
            %v,
            CARAPACE_COMPLINE=context.words_before_cursor + " " + context.raw_prefix%v,
        )

        try:
            result = {RichCompletion(c["Value"], display=c["Display"], description=c["Description"], prefix_len=len(context.raw_prefix), append_closing_quote=False, style=c["Style"]) for c in loads(output)}
        except:
            result = {}
        if len(result) == 0:
            raise StopIteration
        return result

add_one_completer('%v', _%v_completer, 'start')
`, functionName, command, shlex.Escape(command, shlex.Xonsh), cstate.Indent(strings.TrimRight(fragment, "\n"), "        ")+"\n", invocation, stateKwarg, command, functionName)
}
