#compdef example-multi identify convert
function _example-multi_completer {
  local command="$(basename $words[1])"
  local compline=${words[@]:0:$CURRENT}
  local IFS=$'\n'
  local lines

  local hashdirs=""
  if [[ ${words[CURRENT]} == '~'*'/'* && ${words[CURRENT]} != '~/'* ]]; then
    local nd=${${words[CURRENT]#\~}%/*}
    (( ${+nameddirs[$nd]} )) && hashdirs="$nd=${nameddirs[$nd]}"
  fi
  lines="$(CARAPACE_COMPLINE="${compline}" CARAPACE_ZSH_HASH_DIRS="${hashdirs}" example-multi "${command}" _carapace zsh 2>/dev/null)"

  local zstyle message noprefix data
  IFS=$'\001' read -r -d '' zstyle message noprefix data <<<"${lines}"
  # shellcheck disable=SC2154
  zstyle ":completion:${curcontext}:*" list-colors "${zstyle}"
  zstyle ":completion:${curcontext}:*" group-name ''
  [ -z "$message" ] || _message -r "${message}"
  [[ "${noprefix}" = "true" ]] && compstate[insert]=menu
  
  local block tag displays values displaysArr valuesArr
  while IFS=$'\002' read -r -d $'\002' block; do
    IFS=$'\003' read -r -d '' tag displays values <<<"${block}"
    # shellcheck disable=SC2034
    IFS=$'\n' read -r -d $'\004' -A displaysArr <<<"${displays}"$'\004'
    IFS=$'\n' read -r -d $'\004' -A valuesArr <<<"${values}"$'\004'
  
    [[ ${#valuesArr[@]} -gt 1 ]] && _describe -t "${tag}" "${tag}" displaysArr valuesArr -Q -S ''
  done <<<"${data}"
}
compquote '' 2>/dev/null && _example-multi_completer
compdef _example-multi_completer example-multi identify convert

