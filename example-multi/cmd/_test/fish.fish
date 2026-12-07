function _example-multi_completer
  set --local data
  IFS='' set data (env CARAPACE_COMPLINE="$(commandline -cp)" example-multi $argv[1] _carapace fish 2>/dev/null)
  echo $data
end

complete -e example-multi
complete -c example-multi -f -a '(_example-multi_completer example-multi)' -r
complete -e identify
complete -c identify -f -a '(_example-multi_completer identify)' -r
complete -e convert
complete -c convert -f -a '(_example-multi_completer convert)' -r

