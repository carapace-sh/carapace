package state

import (
	"fmt"
	"strings"
)

// Scope is the directory below the runtime location under which
// per-user, per-pid state directories are created:
// <runtime>/<Scope>/<uid>/<pid>. Companion snippets are expected to
// use the same layout, as Prune removes stale directories within it.
const Scope = "carapace/state"

// Setup returns shell code that creates the per-pid state directory
// (<base>/<Scope>/<uid>/<pid>) below the runtime base validated at
// generation time, exports CARAPACE_SHELL_STATE for the completion
// invocation, and writes the given standard state items as state
// files. An empty fragment is returned when no validated base exists,
// so consumers omit the state block entirely. An error is returned
// for unsupported shells and for items the shell does not provide.
func Setup(shell string, items ...string) (string, error) {
	producers := shellProducers[shell]
	content := make([]string, 0, len(items))
	for _, item := range items {
		statement, ok := producers[item]
		if !ok {
			return "", fmt.Errorf("shell %v does not provide state item %q", shell, item)
		}
		content = append(content, statement)
	}
	return Snippet(shell, strings.Join(content, "\n"))
}

// Snippet returns shell code that creates the per-pid state directory
// (<base>/<Scope>/<uid>/<pid>) below the runtime base validated at
// generation time and makes it available for the completion
// invocation. An empty fragment is returned when no validated base
// exists, so consumers omit the state block entirely:
//
//   - bash, bash-ble, oil, zsh: exports CARAPACE_SHELL_STATE within the
//     given content ($_carapace_state remains available)
//   - fish: exports CARAPACE_SHELL_STATE within the given content ($_carapace_state)
//   - nushell: assigns $carapace_state, for with-env usage
//   - elvish: assigns $carapace-state, requires "use path" and "use os" (path:is-dir check, os:stat ownership check)
//   - xonsh: assigns carapace_state and carapace_env['CARAPACE_SHELL_STATE']
//
// The given content is dialect code writing the state files; it is
// placed where the state directory is known to be usable and must not
// carry leading indentation. When the directory cannot be created
// safely, CARAPACE_SHELL_STATE is unset or left empty, so completion
// degrades gracefully. Cleanup is left to Prune; snippets must not
// remove anything themselves.
func Snippet(shell, content string) (string, error) {
	base := Base()
	if base == "" {
		return "", nil
	}
	switch shell {
	case "bash", "bash-ble", "oil", "zsh":
		return splice(posixPrefix(escapePosix(base)), content, posixSuffix, "  "), nil
	case "fish":
		return splice(fishPrefix(escapeFish(base)), content, fishSuffix, "  "), nil
	case "nushell":
		return splice(nushellPrefix(escapeNushell(base)), content, nushellSuffix, "  "), nil
	case "elvish":
		return splice(elvishPrefix(escapeElvish(base)), content, elvishSuffix, "  "), nil
	case "xonsh":
		return splice(xonshPrefix(escapeXonsh(base)), content, xonshSuffix, "    "), nil
	default:
		return "", fmt.Errorf("unsupported shell: %v", shell)
	}
}

// splice joins prefix, indented content and suffix into a fragment.
func splice(prefix, content, suffix, indent string) string {
	var b strings.Builder
	b.WriteString(prefix)
	b.WriteString("\n")
	if content != "" {
		for _, line := range strings.Split(strings.Trim(content, "\n"), "\n") {
			b.WriteString(indent)
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	if suffix != "" {
		b.WriteString(suffix)
		b.WriteString("\n")
	}
	return b.String()
}

func posixPrefix(base string) string {
	return fmt.Sprintf(`local _carapace_state="%v/%v/$(id -u)/$$"
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null && [ ! -L "$_carapace_state" ] && [ -O "$_carapace_state" ]; then
  export CARAPACE_SHELL_STATE="$_carapace_state"`, base, Scope)
}

var posixSuffix = `else
  unset CARAPACE_SHELL_STATE
  _carapace_state=""
fi`

func fishPrefix(base string) string {
	return fmt.Sprintf(`set --local _carapace_state "%v/%v/"(id -u)"/"$fish_pid
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; and not test -L "$_carapace_state"; and test -O "$_carapace_state"
  set --export CARAPACE_SHELL_STATE "$_carapace_state"`, base, Scope)
}

var fishSuffix = `else
  set -e CARAPACE_SHELL_STATE
  set _carapace_state ""
end`

func nushellPrefix(base string) string {
	return fmt.Sprintf(`let carapace_state_new = ("%v" | path join carapace state (id -u | into string) ($nu.pid | into string))
let carapace_ok = (try {
  mkdir $carapace_state_new
  ^chmod 700 $carapace_state_new
  ($carapace_state_new | path type) == "dir"
} catch { false })
let carapace_state = (if $carapace_ok { $carapace_state_new } else { "" })
if $carapace_ok {`, base)
}

var nushellSuffix = `}`

func elvishPrefix(base string) string {
	return fmt.Sprintf(`var carapace-state = (path:join "%v" carapace state (to-string (num (id -u))) (to-string (num $pid)))
var carapace-ok = $false
try {
  mkdir -p -m 700 $carapace-state 2>/dev/null
  set carapace-ok = (and (path:is-dir $carapace-state) (== (os:stat $carapace-state)[sys][uid] (num (id -u))))
} catch { }
if $carapace-ok {`, base)
}

var elvishSuffix = `} else {
  set carapace-state = ""
}`

func xonshPrefix(base string) string {
	return fmt.Sprintf(`import os
carapace_state = os.path.join('%v', 'carapace', 'state', str(os.getuid()), str(os.getpid()))
carapace_ok = False
try:
    os.makedirs(carapace_state, mode=0o700, exist_ok=True)
    if os.path.islink(carapace_state) or os.stat(carapace_state).st_uid != os.getuid():
        carapace_ok = False
    else:
        carapace_ok = True
except Exception:
    carapace_ok = False
if carapace_ok:`, base)
}

var xonshSuffix = `else:
    carapace_state = ''
carapace_env['CARAPACE_SHELL_STATE'] = carapace_state`

// shellProducers holds the state file statements per shell and item;
// each writes into the state directory provided by its dialect.
var shellProducers = map[string]map[string]string{
	"bash":     posixProducers(),
	"bash-ble": posixProducers(),
	"oil": {
		Aliases:   `alias | sed 's/alias //' | sed 's/=.*//' > "$_carapace_state/aliases"`,
		Builtins:  `compgen -b > "$_carapace_state/builtins"`,
		Functions: `compgen -A function > "$_carapace_state/functions"`,
		Jobs:      `jobs 2>/dev/null | while read -r line; do [[ $line =~ \[([0-9]+)\] ]] && echo "%${BASH_REMATCH[1]}"; done > "$_carapace_state/jobs"`,
		Variables: `compgen -v > "$_carapace_state/variables"`,
	},
	"zsh": {
		NamedDirectories: `hash -d > "$_carapace_state/hashdirs" 2>/dev/null`,
		Aliases:          `print -l ${(k)aliases} > "$_carapace_state/aliases"`,
		Builtins:         `print -roC1 -- ${(k)builtins} > "$_carapace_state/builtins"`,
		Functions:        `print -l ${(ok)functions} > "$_carapace_state/functions"`,
		Jobs:             `print -l ${${(k)jobtexts}/#/%} > "$_carapace_state/jobs"`,
		Variables:        `print -l ${(ok)parameters} > "$_carapace_state/variables"`,
	},
	"fish": {
		Aliases:   `alias | string replace -r 'alias ' '' | string replace -r '=.*' '' > "$_carapace_state/aliases"`,
		Builtins:  `builtin --names > "$_carapace_state/builtins"`,
		Functions: `functions --all > "$_carapace_state/functions"`,
		Jobs:      `jobs 2>/dev/null | string match -r '^\d+\s+\d+\s+(running|stopped|suspended|continued)' | string replace -r '^(\d+).*' '%$1' > "$_carapace_state/jobs"`,
		Variables: `set --names > "$_carapace_state/variables"`,
	},
	"nushell": {
		Aliases:   `(scope aliases | get name | uniq | str join "\n") | save -f ($carapace_state | path join "aliases")`,
		Builtins:  `(help commands | where category != "" | get name | each { split row " " | first } | uniq  | str join "\n") | save -f ($carapace_state | path join "builtins")`,
		Functions: `(help commands | where category == "" | get name | each { split row " " | first } | uniq  | str join "\n") | save -f ($carapace_state | path join "functions")`,
		Variables: `(scope variables | get name | uniq | str join "\n") | save -f ($carapace_state | path join "variables")`,
	},
	"elvish": {
		Builtins: `print (keys $builtin: | to-lines | slurp) > (path:join $carapace-state builtins)`,
	},
	"xonsh": {
		Aliases:   `with open(os.path.join(carapace_state, 'aliases'), 'w') as f: f.write('\n'.join(__xonsh__.aliases.keys()))`,
		Builtins:  `with open(os.path.join(carapace_state, 'builtins'), 'w') as f: f.write('\n'.join(vars(__xonsh__.builtins).keys()))`,
		Functions: `with open(os.path.join(carapace_state, 'functions'), 'w') as f: f.write('\n'.join(k for k, v in __xonsh__.ctx.items() if callable(v)))`,
		Variables: `with open(os.path.join(carapace_state, 'variables'), 'w') as f: f.write('\n'.join(__xonsh__.env.keys()))`,
	},
}

// posixProducers returns the state file statements shared by the
// POSIX-like shells.
func posixProducers() map[string]string {
	return map[string]string{
		Aliases:   `compgen -a > "$_carapace_state/aliases"`,
		Builtins:  `compgen -b > "$_carapace_state/builtins"`,
		Functions: `compgen -A function > "$_carapace_state/functions"`,
		Jobs:      `jobs 2>/dev/null | while read -r line; do [[ $line =~ \[([0-9]+)\] ]] && echo "%${BASH_REMATCH[1]}"; done > "$_carapace_state/jobs"`,
		Variables: `compgen -v > "$_carapace_state/variables"`,
	}
}
