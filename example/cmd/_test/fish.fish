function _example_completion
  set --local data
  IFS='' set data (env CARAPACE_COMPLINE="$(commandline -cp)" example _carapace fish 2>/dev/null)
  echo $data
end

complete -e example
complete -c example -f -a '(_example_completion)' -r

