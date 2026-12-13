// Package zsh provides zsh completion
package zsh

import (
	"fmt"
	"slices"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	cstate "github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/uid"
	"github.com/spf13/cobra"
)

// stateFragment sets up the per-pid state directory and writes the
// hash -d table to the hashdirs state file, sharing the guarded setup
// with the pkg/state snippet fragments.
func stateFragment() string {
	items, err := cstate.Selected("zsh")
	if err != nil || !slices.Contains(items, cstate.NamedDirectories) {
		return ""
	}
	fragment, err := cstate.Setup("zsh", cstate.NamedDirectories)
	if err != nil {
		return ""
	}
	return indent(strings.TrimRight(fragment, "\n"), "  ")
}

// indent prefixes every line including the first with the given prefix.
func indent(script, prefix string) string {
	return prefix + strings.ReplaceAll(script, "\n", "\n"+prefix)
}

// Snippet creates the zsh completion script.
func Snippet(cmd *cobra.Command) string {
	return SnippetSingle(cmd.Name(), false)
}

// SnippetMulti creates a multi-completer zsh completion script.
func SnippetMulti(names []string, defaultName string, snippetFuncs string) string {
	return fmt.Sprintf(`#compdef %[3]v
# shellcheck shell=bash disable=SC1087,SC2034,SC2086,SC2124,SC2154,SC2155,SC2174
%[4]vfunction _%[1]v_completer {
  local command="$(basename $words[1])"
  local compline=${words[@]:0:$CURRENT}
  local IFS=$'\n'
  local lines

%[5]v
  lines="$(CARAPACE_COMPLINE="${compline}" CARAPACE_SHELL_STATE="${_carapace_state}" %[2]v "${command}" _carapace zsh 2>/dev/null)"

  local zstyle message noprefix data
  IFS=$'\001' read -r -d '' zstyle message noprefix data <<<"${lines}"
  zstyle ":completion:${curcontext}:*" list-colors "${zstyle}"
  zstyle ":completion:${curcontext}:*" group-name ''
  [ -z "$message" ] || _message -r "${message}"
  [[ "${noprefix}" = "true" ]] && compstate[insert]=menu
  
  local block tag suffix displays values displaysArr valuesArr
  while IFS=$'\002' read -r -d $'\002' block; do
    IFS=$'\003' read -r -d '' tag suffix displays values <<<"${block}"
    IFS=$'\n' read -r -d $'\004' -A displaysArr <<<"${displays}"$'\004'
    IFS=$'\n' read -r -d $'\004' -A valuesArr <<<"${values}"$'\004'
  
    if [[ -z "${suffix}" ]]; then
      _describe -t "${tag}" "${tag}" displaysArr valuesArr -Q -S ''
    else
      _describe -t "${tag}" "${tag}" displaysArr valuesArr -Q -S "${suffix}" -r ' '
    fi
  done <<<"${data}"
}
compquote '' 2>/dev/null && _%[1]v_completer
compdef _%[1]v_completer %[3]v
`, defaultName, shlex.Quote(uid.Executable(), shlex.Zsh), shlex.Join(names, shlex.Zsh), snippetFuncs, stateFragment())
}

// SnippetSingle creates a single-command zsh completion script.
// When explicitCommand is true, the command name is included in the invocation
// (for multi-completer subcommands). When false, the executable is invoked
// without an explicit command (standalone mode).
func SnippetSingle(command string, explicitCommand bool) string {

	invocation := fmt.Sprintf("%v _carapace zsh", shlex.Quote(uid.Executable(), shlex.Zsh))
	if explicitCommand {
		invocation = fmt.Sprintf("%v %v _carapace zsh", shlex.Quote(uid.Executable(), shlex.Zsh), shlex.Quote(command, shlex.Zsh))
	}

	return fmt.Sprintf(`#compdef %[1]v
# shellcheck shell=bash disable=SC1087,SC2034,SC2086,SC2124,SC2154,SC2155,SC2174
function _%[1]v_completion {
  local compline=${words[@]:0:$CURRENT}
  local IFS=$'\n'
  local lines

%[4]v
  lines="$(CARAPACE_COMPLINE="${compline}" CARAPACE_SHELL_STATE="${_carapace_state}" %[2]v 2>/dev/null)"

  local zstyle message noprefix data
  IFS=$'\001' read -r -d '' zstyle message noprefix data <<<"${lines}"
  zstyle ":completion:${curcontext}:*" list-colors "${zstyle}"
  zstyle ":completion:${curcontext}:*" group-name ''
  [ -z "$message" ] || _message -r "${message}"
  [[ "${noprefix}" = "true" ]] && compstate[insert]=menu
  
  local block tag suffix displays values displaysArr valuesArr
  while IFS=$'\002' read -r -d $'\002' block; do
    IFS=$'\003' read -r -d '' tag suffix displays values <<<"${block}"
    IFS=$'\n' read -r -d $'\004' -A displaysArr <<<"${displays}"$'\004'
    IFS=$'\n' read -r -d $'\004' -A valuesArr <<<"${values}"$'\004'
  
    if [[ -z "${suffix}" ]]; then
      _describe -t "${tag}" "${tag}" displaysArr valuesArr -Q -S ''
    else
      _describe -t "${tag}" "${tag}" displaysArr valuesArr -Q -S "${suffix}" -r ' '
    fi
  done <<<"${data}"
}
compquote '' 2>/dev/null && _%[1]v_completion
compdef _%[1]v_completion %[1]v`, command, invocation, shlex.Quote(command, shlex.Zsh), stateFragment())
}
