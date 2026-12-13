package state

import (
	"fmt"
	"strings"
)

// Scope is the directory below the runtime location (XDG_RUNTIME_DIR,
// falling back to TMPDIR) under which per-user, per-pid state
// directories are created: <runtime>/<Scope>/<uid>/<pid>.
// Companion snippets are expected to use the same layout, as Prune
// removes stale directories within it.
const Scope = "carapace/state"

// Setup returns shell code that resolves the state directory
// (<runtime>/<Scope>/<uid>/<pid>), creates it with restrictive
// permissions after an ownership check, exports
// CARAPACE_SHELL_STATE for the completion invocation, and writes the
// given standard state items as state files. An error is returned for
// unsupported shells and for items the shell does not provide.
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

// Snippet returns shell code that resolves the state directory
// (<runtime>/<Scope>/<uid>/<pid>), creates it with restrictive
// permissions after an ownership check, and makes it available for
// the completion invocation:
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
	switch shell {
	case "bash", "bash-ble", "oil", "zsh":
		return splice(posixPrefix, content, posixSuffix, "  "), nil
	case "fish":
		return splice(fishPrefix, content, fishSuffix, "  "), nil
	case "nushell":
		return splice(nushellPrefix, content, nushellSuffix, "  "), nil
	case "elvish":
		return splice(elvishPrefix, content, elvishSuffix, "  "), nil
	case "xonsh":
		return splice(xonshPrefix, content, xonshSuffix, "    "), nil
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

var posixPrefix = fmt.Sprintf(`local _carapace_base=""
if [ -n "$XDG_RUNTIME_DIR" ] && [ ! -L "$XDG_RUNTIME_DIR" ] && [ -d "$XDG_RUNTIME_DIR" ] && [ -O "$XDG_RUNTIME_DIR" ]; then
  _carapace_base="$XDG_RUNTIME_DIR"
elif [ -n "$TMPDIR" ] && [ ! -L "$TMPDIR" ] && [ -d "$TMPDIR" ] && [ -O "$TMPDIR" ]; then
  _carapace_base="$TMPDIR"
fi
local _carapace_scope="$_carapace_base/%v/${UID:-$(id -u)}"
local _carapace_state="$_carapace_scope/$$"
if [ -n "$_carapace_base" ] && mkdir -m 700 -p "$_carapace_state" 2>/dev/null && [ ! -L "$_carapace_state" ] && [ -O "$_carapace_state" ] && [ ! -L "$_carapace_scope" ] && [ -O "$_carapace_scope" ] && [ ! -L "$_carapace_base/%v" ] && [ ! -L "$_carapace_base/carapace" ]; then
  export CARAPACE_SHELL_STATE="$_carapace_state"`, Scope, Scope)

var posixSuffix = `else
  unset CARAPACE_SHELL_STATE
  _carapace_state=""
fi`

var fishPrefix = fmt.Sprintf(`set --local _carapace_base ""
if set -q XDG_RUNTIME_DIR; and test -d "$XDG_RUNTIME_DIR"; and test -O "$XDG_RUNTIME_DIR"; and not test -L "$XDG_RUNTIME_DIR"
  set _carapace_base "$XDG_RUNTIME_DIR"
else if set -q TMPDIR; and test -d "$TMPDIR"; and test -O "$TMPDIR"; and not test -L "$TMPDIR"
  set _carapace_base "$TMPDIR"
end
set --local _carapace_scope "$_carapace_base/%v/"(id -u)
set --local _carapace_state "$_carapace_scope/"$fish_pid
if test -n "$_carapace_base"; and mkdir -m 700 -p "$_carapace_state" 2>/dev/null; and not test -L "$_carapace_state"; and test -O "$_carapace_state"; and not test -L "$_carapace_scope"; and test -O "$_carapace_scope"; and not test -L "$_carapace_base/%v"; and not test -L "$_carapace_base/carapace"
  set --export CARAPACE_SHELL_STATE "$_carapace_state"`, Scope, Scope)

var fishSuffix = `else
  set -e CARAPACE_SHELL_STATE
  set _carapace_state ""
end`

var nushellPrefix = `let carapace_user = (id -un | str trim)
let carapace_base = (if (($env.XDG_RUNTIME_DIR? | default "") != "") and (($env.XDG_RUNTIME_DIR | path type) == "dir") and ((ls -l ($env.XDG_RUNTIME_DIR | path dirname) | where name == $env.XDG_RUNTIME_DIR | get 0?.user? | default "" | str trim) == $carapace_user) {
  $env.XDG_RUNTIME_DIR
} else if (($env.TMPDIR? | default "") != "") and (($env.TMPDIR | path type) == "dir") and ((ls -l ($env.TMPDIR | path dirname) | where name == $env.TMPDIR | get 0?.user? | default "" | str trim) == $carapace_user) {
  $env.TMPDIR
} else {
  ""
})
let carapace_scope = ($carapace_base | path join carapace state (id -u | into string))
let carapace_state_new = ($carapace_scope | path join ($nu.pid | into string))
let carapace_ok = (if $carapace_base == "" {
  false
} else {
  try {
    mkdir $carapace_state_new
    ^chmod 700 $carapace_state_new
    ((($carapace_base | path join carapace) | path type) == "dir") and ((($carapace_base | path join carapace state) | path type) == "dir") and (($carapace_scope | path type) == "dir") and (($carapace_state_new | path type) == "dir") and ((ls -l $carapace_scope | where name == $carapace_state_new | get 0.user | str trim) == $carapace_user) and ((ls -l ($carapace_scope | path dirname) | where name == $carapace_scope | get 0.user | str trim) == $carapace_user)
  } catch { false }
})
let carapace_state = (if $carapace_ok { $carapace_state_new } else { "" })
if $carapace_ok {`

var nushellSuffix = `}`

var elvishPrefix = `var carapace-uid = (num (id -u))
var carapace-base = ""
if (and (has-env XDG_RUNTIME_DIR) (path:is-dir $E:XDG_RUNTIME_DIR) (== (os:stat $E:XDG_RUNTIME_DIR)[sys][uid] $carapace-uid)) {
  set carapace-base = $E:XDG_RUNTIME_DIR
}
if (and (eq $carapace-base "") (has-env TMPDIR) (path:is-dir $E:TMPDIR) (== (os:stat $E:TMPDIR)[sys][uid] $carapace-uid)) {
  set carapace-base = $E:TMPDIR
}
var carapace-scope = (path:join $carapace-base carapace state (to-string $carapace-uid))
var carapace-state = (path:join $carapace-scope (to-string (num $pid)))
var carapace-ok = $false
if (not-eq $carapace-base "") {
  try {
    mkdir -p -m 700 $carapace-state 2>/dev/null
    set carapace-ok = (and (path:is-dir (path:join $carapace-base carapace)) (path:is-dir (path:join $carapace-base carapace state)) (path:is-dir $carapace-scope) (path:is-dir $carapace-state) (== (os:stat $carapace-scope)[sys][uid] $carapace-uid) (== (os:stat $carapace-state)[sys][uid] $carapace-uid))
  } catch { }
}
if $carapace-ok {`

var elvishSuffix = `} else {
  set carapace-state = ""
}`

var xonshPrefix = fmt.Sprintf(`import os
carapace_base = ""
for candidate in [os.environ.get('XDG_RUNTIME_DIR'), os.environ.get('TMPDIR')]:
    if candidate and not os.path.islink(candidate) and os.path.isdir(candidate) and os.stat(candidate).st_uid == os.getuid():
        carapace_base = candidate
        break
carapace_scope = os.path.join(carapace_base, '%v', str(os.getuid()))
carapace_state = os.path.join(carapace_scope, str(os.getpid()))
carapace_ok = False
if carapace_base:
    try:
        os.makedirs(carapace_state, mode=0o700, exist_ok=True)
        if os.path.islink(os.path.join(carapace_base, '%v')) or os.path.islink(os.path.join(carapace_base, 'carapace')) or os.path.islink(carapace_scope) or os.path.islink(carapace_state) or os.stat(carapace_state).st_uid != os.getuid() or os.stat(carapace_scope).st_uid != os.getuid():
            carapace_ok = False
        else:
            carapace_ok = True
    except Exception:
        carapace_ok = False
if carapace_ok:`, Scope, Scope)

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
