#!/bin/bash
_example-multi_completer() {
  export COMP_LINE
  export COMP_POINT
  export COMP_TYPE
  export COMP_WORDBREAKS
  local _carapace_state="/run/user/1000/carapace/state/1000/$$"
  if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; then
    compgen -a > "$_carapace_state/aliases"
    compgen -b > "$_carapace_state/builtins"
    compgen -A function > "$_carapace_state/functions"
    jobs 2>/dev/null | while read -r line; do [[ $line =~ \[([0-9]+)\] ]] && echo "%${BASH_REMATCH[1]}"; done > "$_carapace_state/jobs"
    compgen -v > "$_carapace_state/variables"
  fi
  local nospace data compline="${COMP_LINE:0:${COMP_POINT}}"
  local command="${COMP_WORDS[0]}"

  data=$(CARAPACE_COMPLINE="${compline}" CARAPACE_STATE_DIR="${_carapace_state}" example-multi "${command}" _carapace bash 2>/dev/null)

  IFS=$'\001' read -r -d '' nospace data <<<"${data}"
  mapfile -t COMPREPLY < <(echo "${data}")
  unset COMPREPLY[-1]

  [ "${nospace}" = true ] && compopt -o nospace
  local IFS=$'\n'
  [[ "${COMPREPLY[*]}" == "" ]] && COMPREPLY=() # fix for mapfile creating a non-empty array from empty command output
}



_example-multi_completer_ble() {
  if [[ ${BLE_ATTACHED-} ]]; then
    [[ :$comp_type: == *:auto:* ]] && return

    compopt -o ble/no-default
    bleopt complete_menu_style=desc

    local command="${COMP_WORDS[0]}"
    local compline="${COMP_LINE:0:${COMP_POINT}}"
    local IFS=$'\n'
    local c
    local _carapace_state="/run/user/1000/carapace/state/1000/$$"
    if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; then
      compgen -a > "$_carapace_state/aliases"
      compgen -b > "$_carapace_state/builtins"
      compgen -A function > "$_carapace_state/functions"
      jobs 2>/dev/null | while read -r line; do [[ $line =~ \[([0-9]+)\] ]] && echo "%${BASH_REMATCH[1]}"; done > "$_carapace_state/jobs"
      compgen -v > "$_carapace_state/variables"
    fi
    mapfile -t c < <(CARAPACE_COMPLINE="$compline" CARAPACE_STATE_DIR="${_carapace_state}" example-multi "${command}" _carapace bash-ble)
    [[ "${c[*]}" == "" ]] && c=() # fix for mapfile creating a non-empty array from empty command output

    local cand
    for cand in "${c[@]}"; do
      [ ! -z "$cand" ] && ble/complete/cand/yield mandb "${cand%$'\t'*}" "${cand##*$'\t'}"
    done
  else
    complete -F _example-multi_completer example-multi identify convert
  fi
}

complete -F _example-multi_completer_ble example-multi identify convert

