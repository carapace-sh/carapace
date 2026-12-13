// Package fish provides fish completion
package fish

import (
	"fmt"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	cstate "github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/uid"
	"github.com/spf13/cobra"
)

// stateFragment returns the state fragment selected by CARAPACE_STATE
// and the environment assignment passing it to the invocation.
func stateFragment() (string, string) {
	fragment, err := cstate.SetupSelected("fish")
	if err != nil || fragment == "" {
		return "", ""
	}
	return cstate.Indent(strings.TrimRight(fragment, "\n"), "  ") + "\n", ` CARAPACE_SHELL_STATE="$_carapace_state"`
}

// Snippet creates the fish completion script.
func Snippet(cmd *cobra.Command) string {
	return SnippetSingle(cmd.Name(), false)
}

// SnippetMulti creates a multi-completer fish completion script.
func SnippetMulti(names []string, defaultName string, snippetFuncs string) string {
	fragment, stateEnv := stateFragment()
	complete := make([]string, 0, len(names)*2)
	for _, name := range names {
		quoted := shlex.Quote(name, shlex.Fish)
		complete = append(complete,
			fmt.Sprintf(`complete -e %[2]v`, defaultName, quoted),
			fmt.Sprintf(`complete -c %[2]v -f -a '(_%[1]v_completer %[2]v)' -r`, defaultName, quoted),
		)
	}
	return fmt.Sprintf(`%[4]vfunction _%[1]v_completer
%[5]v  CARAPACE_COMPLINE="$(commandline -cp)"%[6]v %[2]v $argv[1] _carapace fish 2>/dev/null
end

%v
`, defaultName, shlex.Quote(uid.Executable(), shlex.Fish), strings.Join(complete, "\n"), snippetFuncs, fragment, stateEnv)
}

// SnippetSingle creates a single-command fish completion script.
// When explicitCommand is true, the command name is included in the invocation
// (for multi-completer subcommands). When false, the executable is invoked
// without an explicit command (standalone mode).
func SnippetSingle(command string, explicitCommand bool) string {
	fragment, stateEnv := stateFragment()

	invocation := fmt.Sprintf("%v _carapace fish", shlex.Quote(uid.Executable(), shlex.Fish))
	if explicitCommand {
		invocation = fmt.Sprintf("%v %v _carapace fish", shlex.Quote(uid.Executable(), shlex.Fish), shlex.Quote(command, shlex.Fish))
	}

	return fmt.Sprintf(`function _%[1]v_completion
%[5]v  CARAPACE_COMPLINE="$(commandline -cp)"%[6]v %[2]v 2>/dev/null
end

complete -e %[3]v
complete -c %[4]v -f -a '(_%[1]v_completion)' -r
`, command, invocation, shlex.Quote(command, shlex.Fish), shlex.Quote(command, shlex.Fish), fragment, stateEnv)
}
