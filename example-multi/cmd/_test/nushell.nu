let carapace_state = ("/run/user/1000" | path join carapace state (id -u | into string) ($nu.pid | into string))
let carapace_ok = (try {
  mkdir $carapace_state
  ^chmod 700 $carapace_state
  true
} catch { false })
if $carapace_ok {
  (scope aliases | get name | uniq | str join "\n") | save -f ($carapace_state | path join "aliases")
  (help commands | where category != "" | get name | each { split row " " | first } | uniq  | str join "\n") | save -f ($carapace_state | path join "builtins")
  (help commands | where category == "" | get name | each { split row " " | first } | uniq  | str join "\n") | save -f ($carapace_state | path join "functions")
  (scope variables | get name | uniq | str join "\n") | save -f ($carapace_state | path join "variables")
}
let example__multi_completer = {|place|
    # backwards compatible workaround for positional completer input, see nushell #18791
    let spans = (if ($place | describe) =~ "record" { $place.command } else { $place })
    with-env { CARAPACE_SHELL_STATE: $carapace_state } {
        example-multi $spans.0 _carapace nushell ...$spans | from json
    }
}

mut current = (($env | default {} config).config | default {} completions)
$current.completions = ($current.completions | default {} external)
$current.completions.external = ($current.completions.external
    | default true enable
    |# backwards compatible workaround for default, see nushell #15654
    | upsert completer { if $in == null { $example__multi_completer } else { $in } })

$env.config = $current

