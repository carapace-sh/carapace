package nushell

import (
	"fmt"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	cstate "github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/uid"
	"github.com/spf13/cobra"
)

// stateFragment returns the state fragment selected by CARAPACE_STATE
// and the invocation wrapped into its environment when present.
func stateFragment(invocation string) (string, string) {
	fragment, err := cstate.SetupSelected("nushell")
	if err != nil || fragment == "" {
		return "", invocation
	}
	return fragment, fmt.Sprintf("with-env { CARAPACE_STATE_DIR: $carapace_state } { %v }", invocation)
}

func sanitizeName(s string) string {
	return strings.ReplaceAll(s, "-", "__")
}

// Snippet creates the nushell completion script.
func Snippet(cmd *cobra.Command) string {
	return SnippetSingle(cmd.Name(), false)
}

// SnippetMulti creates a multi-completer nushell completion script.
func SnippetMulti(names []string, defaultName string, snippetFuncs string) string {
	invocation := fmt.Sprintf("%v $spans.0 _carapace nushell ...$spans | from json", shlex.Quote(uid.Executable(), shlex.Nushell))
	fragment, wrapped := stateFragment(invocation)
	return fmt.Sprintf(`%[4]vlet %[1]v_completer = {|place|
    # backwards compatible workaround for positional completer input, see nushell #18791
    let spans = (if ($place | describe) =~ "record" { $place.command } else { $place })
%[5]v    %[2]v
}

mut current = (($env | default {} config).config | default {} completions)
$current.completions = ($current.completions | default {} external)
$current.completions.external = ($current.completions.external
    | default true enable
    |# backwards compatible workaround for default, see nushell #15654
    | upsert completer { if $in == null { $%[1]v_completer } else { $in } })

$env.config = $current
`, sanitizeName(defaultName), wrapped, "", snippetFuncs, cstate.Indent(strings.TrimRight(fragment, "\n"), "    ")+"\n")
}

// SnippetSingle creates a single-command nushell completion script.
// When explicitCommand is true, the command name is included in the invocation
// (for multi-completer subcommands) and the full config setup is included.
// When false, only the minimal completer function is generated (standalone mode).
func SnippetSingle(command string, explicitCommand bool) string {

	if explicitCommand {
		invocation := fmt.Sprintf("%v %v _carapace nushell ...$spans | from json", shlex.Quote(uid.Executable(), shlex.Nushell), shlex.Quote(command, shlex.Nushell))
		fragment, wrapped := stateFragment(invocation)
		return fmt.Sprintf(`let %[2]v_completer = {|place|
    # backwards compatible workaround for positional completer input, see nushell #18791
    let spans = (if ($place | describe) =~ "record" { $place.command } else { $place })
%[4]v    %[1]v
}

mut current = (($env | default {} config).config | default {} completions)
$current.completions = ($current.completions | default {} external)
$current.completions.external = ($current.completions.external
    | default true enable
    |# backwards compatible workaround for default, see nushell #15654
    | upsert completer { if $in == null { $%[2]v_completer } else { $in } })

$env.config = $current
`, wrapped, sanitizeName(command), shlex.Quote(command, shlex.Nushell), cstate.Indent(strings.TrimRight(fragment, "\n"), "    ")+"\n")
	}

	invocation := fmt.Sprintf("%v _carapace nushell ...$spans | from json", shlex.Quote(uid.Executable(), shlex.Nushell))
	fragment, wrapped := stateFragment(invocation)
	return fmt.Sprintf(`let %v_completer = {|place|
    # backwards compatible workaround for positional completer input, see nushell #18791
    let spans = (if ($place | describe) =~ "record" { $place.command } else { $place })
%v    %v
}`, sanitizeName(command), cstate.Indent(strings.TrimRight(fragment, "\n"), "    ")+"\n", wrapped)
}
