package bash_ble

import (
	"fmt"
	"regexp"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/internal/shell/bash"
	cstate "github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/uid"

	"github.com/spf13/cobra"
)

// stateFragment returns the state fragment selected by CARAPACE_STATE
// and the environment assignment passing it to the invocation. The
// ble.sh branch duplicates the fragment of the plain completer, as
// only one of the two runs per completion.
func stateFragment() (string, string) {
	fragment, err := cstate.SetupSelected("bash-ble")
	if err != nil || fragment == "" {
		return "", ""
	}
	return cstate.Indent(strings.TrimRight(fragment, "\n"), "    ") + "\n", ` CARAPACE_STATE_DIR="${_carapace_state}"`
}

// Snippet creates the bash-ble completion script.
func Snippet(cmd *cobra.Command) string {
	return SnippetSingle(cmd.Name(), false)
}

// SnippetMulti creates a multi-completer bash-ble completion script.
func SnippetMulti(names []string, defaultName string, snippetFuncs string) string {
	bashSnip := bash.SnippetMulti(names, defaultName, snippetFuncs)
	bashSnip = regexp.MustCompile(`complete -o noquote -F [^\n]+`).ReplaceAllString(bashSnip, "")

	quotedJoined := strings.Join(quoteAll(names), " ")
	fragment, stateEnv := stateFragment()

	return fmt.Sprintf(`%v
_%[2]v_completer_ble() {
  if [[ ${BLE_ATTACHED-} ]]; then
    [[ :$comp_type: == *:auto:* ]] && return

    compopt -o ble/no-default
    bleopt complete_menu_style=desc

    local command="${COMP_WORDS[0]}"
    local compline="${COMP_LINE:0:${COMP_POINT}}"
    local IFS=$'\n'
    local c
%[5]v    mapfile -t c < <(CARAPACE_COMPLINE="$compline"%[6]v %[3]v "${command}" _carapace bash-ble)
    [[ "${c[*]}" == "" ]] && c=() # fix for mapfile creating a non-empty array from empty command output

    local cand
    for cand in "${c[@]}"; do
      [ ! -z "$cand" ] && ble/complete/cand/yield mandb "${cand%%$'\t'*}" "${cand##*$'\t'}"
    done
  else
    complete -F _%[2]v_completer %[4]v
  fi
}

complete -F _%[2]v_completer_ble %[4]v
`, bashSnip, defaultName, shlex.Quote(uid.Executable(), shlex.Bash), quotedJoined, fragment, stateEnv)
}

// SnippetSingle creates a single-command bash-ble completion script.
// When explicitCommand is true, the command name is included in the invocation
// (for multi-completer subcommands). When false, the executable is invoked
// without an explicit command (standalone mode).
func SnippetSingle(command string, explicitCommand bool) string {

	bashSnip := bash.SnippetSingle(command, explicitCommand)
	if explicitCommand {
		bashSnip = regexp.MustCompile(`complete -o noquote -F [^\n]+`).ReplaceAllString(bashSnip, "")
	} else {
		bashSnip = regexp.MustCompile(`complete -F [^\n]+`).ReplaceAllString(bashSnip, "")
	}

	invocation := fmt.Sprintf("%v _carapace bash-ble", shlex.Quote(uid.Executable(), shlex.Bash))
	if explicitCommand {
		invocation = fmt.Sprintf("%v %v _carapace bash-ble", shlex.Quote(uid.Executable(), shlex.Bash), shlex.Quote(command, shlex.Bash))
	}
	fragment, stateEnv := stateFragment()

	return fmt.Sprintf(`%v
_%[2]v_completion_ble() {
  if [[ ${BLE_ATTACHED-} ]]; then
    [[ :$comp_type: == *:auto:* ]] && return

    compopt -o ble/no-default
    bleopt complete_menu_style=desc

    local compline="${COMP_LINE:0:${COMP_POINT}}"
    local IFS=$'\n'
    local c
%[5]v    mapfile -t c < <(CARAPACE_COMPLINE="$compline"%[6]v %[3]v)
    [[ "${c[*]}" == "" ]] && c=() # fix for mapfile creating a non-empty array from empty command output

    local cand
    for cand in "${c[@]}"; do
      [ ! -z "$cand" ] && ble/complete/cand/yield mandb "${cand%%$'\t'*}" "${cand##*$'\t'}"
    done
  else
    complete -F _%[2]v_completion %[2]v
  fi
}

complete -F _%[2]v_completion_ble %[2]v
`, bashSnip, command, invocation, shlex.Quote(command, shlex.Bash), fragment, stateEnv)
}

func quoteAll(names []string) []string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = shlex.Quote(name, shlex.Bash)
	}
	return quoted
}
