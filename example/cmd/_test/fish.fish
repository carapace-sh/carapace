function _example_completion
  set --local _carapace_state "/run/user/1000/carapace/state/"(id -u)"/"$fish_pid
  if mkdir -m 700 -p "$_carapace_state" 2>/dev/null
    alias | string replace -r 'alias ' '' | string replace -r '=.*' '' > "$_carapace_state/aliases"
    builtin --names > "$_carapace_state/builtins"
    functions --all > "$_carapace_state/functions"
    jobs 2>/dev/null | string match -r '^\d+\s+\d+\s+(running|stopped|suspended|continued)' | string replace -r '^(\d+).*' '%$1' > "$_carapace_state/jobs"
    set --names > "$_carapace_state/variables"
  end
  CARAPACE_COMPLINE="$(commandline -cp)" CARAPACE_SHELL_STATE="$_carapace_state" example _carapace fish 2>/dev/null
end

complete -e example
complete -c example -f -a '(_example_completion)' -r

