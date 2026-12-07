function _example_completion
  CARAPACE_COMPLINE="$(commandline -cp)" example _carapace fish 2>/dev/null
end

complete -e example
complete -c example -f -a '(_example_completion)' -r

