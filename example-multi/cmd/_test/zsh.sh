#compdef example-multi identify convert
# shellcheck shell=bash disable=SC1087,SC2034,SC2086,SC2124,SC2154,SC2155,SC2174
function _example-multi_completer {
  local command="$(basename $words[1])"
  local compline=${words[@]:0:$CURRENT}
  local IFS=$'\n'
  local lines

  local _carapace_base=""
  if [ -n "$XDG_RUNTIME_DIR" ] && [ ! -L "$XDG_RUNTIME_DIR" ] && [ -d "$XDG_RUNTIME_DIR" ] && [ -O "$XDG_RUNTIME_DIR" ]; then
    _carapace_base="$XDG_RUNTIME_DIR"
  elif [ -n "$TMPDIR" ] && [ ! -L "$TMPDIR" ] && [ -d "$TMPDIR" ] && [ -O "$TMPDIR" ]; then
    _carapace_base="$TMPDIR"
  fi
  local _carapace_scope="$_carapace_base/carapace/state/${UID:-$(id -u)}"
  local _carapace_state="$_carapace_scope/$$"
  if [ -n "$_carapace_base" ] && mkdir -m 700 -p "$_carapace_state" 2>/dev/null && [ ! -L "$_carapace_state" ] && [ -O "$_carapace_state" ] && [ ! -L "$_carapace_scope" ] && [ -O "$_carapace_scope" ] && [ ! -L "$_carapace_base/carapace/state" ] && [ ! -L "$_carapace_base/carapace" ]; then
    export CARAPACE_SHELL_STATE="$_carapace_state"
    hash -d > "$_carapace_state/hashdirs" 2>/dev/null
  else
    unset CARAPACE_SHELL_STATE
    _carapace_state=""
  fi
  lines="$(CARAPACE_COMPLINE="${compline}" CARAPACE_SHELL_STATE="${_carapace_state}" example-multi "${command}" _carapace zsh 2>/dev/null)"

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
compquote '' 2>/dev/null && _example-multi_completer
compdef _example-multi_completer example-multi identify convert

