function _example_completion
  set --local _carapace_state "/run/user/1000/carapace/state/1000/"$fish_pid
  if mkdir -m 700 -p "$_carapace_state" 2>/dev/null
    builtin --names > "$_carapace_state/builtins"
    functions --all > "$_carapace_state/functions"
    jobs 2>/dev/null | string replace -rf '^(\d+)\s+\S+\s+\S+\s+(running|stopped|suspended|continued).*' '%$1' > "$_carapace_state/jobs"
    set --names > "$_carapace_state/variables"
  end
  CARAPACE_COMPLINE="$(commandline -cp)" CARAPACE_STATE_DIR="$_carapace_state" example _carapace fish 2>/dev/null
end

complete -e example
complete -c example -f -a '(_example_completion)' -r

