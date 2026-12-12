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

var posixPrefix = fmt.Sprintf(`local _carapace_base="${XDG_RUNTIME_DIR:-${TMPDIR:-/tmp}}"
local _carapace_scope="$_carapace_base/%v/${UID:-$(id -u)}"
local _carapace_state="$_carapace_scope/$$"
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null && [ ! -L "$_carapace_state" ] && [ -O "$_carapace_state" ] && [ ! -L "$_carapace_scope" ] && [ -O "$_carapace_scope" ] && [ ! -L "$_carapace_base/%v" ] && [ ! -L "$_carapace_base/carapace" ]; then
  export CARAPACE_SHELL_STATE="$_carapace_state"`, Scope, Scope)

var posixSuffix = `else
  unset CARAPACE_SHELL_STATE
  _carapace_state=""
fi`

var fishPrefix = fmt.Sprintf(`set --local _carapace_base ""
if set -q XDG_RUNTIME_DIR; and test -d "$XDG_RUNTIME_DIR"; and test -O "$XDG_RUNTIME_DIR"; and not test -L "$XDG_RUNTIME_DIR"
  set _carapace_base "$XDG_RUNTIME_DIR"
else
  set _carapace_base (set -q TMPDIR; and echo $TMPDIR; or echo /tmp)
end
set --local _carapace_scope "$_carapace_base/%v/"(id -u)
set --local _carapace_state "$_carapace_scope/"(string replace -r '.*\.' '' -- %%self)
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; and not test -L "$_carapace_state"; and test -O "$_carapace_state"; and not test -L "$_carapace_scope"; and test -O "$_carapace_scope"; and not test -L "$_carapace_base/%v"; and not test -L "$_carapace_base/carapace"
  set --export CARAPACE_SHELL_STATE "$_carapace_state"`, Scope, Scope)

var fishSuffix = `else
  set -e CARAPACE_SHELL_STATE
  set _carapace_state ""
end`

var nushellPrefix = `let carapace_base = (if (($env.XDG_RUNTIME_DIR? | default "") != "") and (($env.XDG_RUNTIME_DIR | path type) == "dir") {
  $env.XDG_RUNTIME_DIR
} else {
  ($env.TMPDIR? | default '/tmp')
})
let carapace_user = (id -un | str trim)
let carapace_scope = ($carapace_base | path join carapace state (id -u | into string))
let carapace_state_new = ($carapace_scope | path join ($nu.pid | into string))
let carapace_ok = (try {
  mkdir $carapace_state_new
  ^chmod 700 $carapace_state_new
  ((($carapace_base | path join carapace) | path type) == "dir") and ((($carapace_base | path join carapace state) | path type) == "dir") and (($carapace_scope | path type) == "dir") and (($carapace_state_new | path type) == "dir") and ((ls -l $carapace_scope | where name == $carapace_state_new | get 0.user | str trim) == $carapace_user) and ((ls -l ($carapace_scope | path dirname) | where name == $carapace_scope | get 0.user | str trim) == $carapace_user)
} catch { false })
let carapace_state = (if $carapace_ok { $carapace_state_new } else { "" })
if $carapace_ok {`

var nushellSuffix = `}`

var elvishPrefix = `var carapace-base = (if (and (has-env XDG_RUNTIME_DIR) (path:is-dir $E:XDG_RUNTIME_DIR)) { put $E:XDG_RUNTIME_DIR } else { put (if (has-env TMPDIR) { get-env TMPDIR } else { put /tmp }) })
var carapace-uid = (num (id -u))
var carapace-scope = (path:join $carapace-base carapace state (to-string $carapace-uid))
var carapace-state = (path:join $carapace-scope (to-string (num $pid)))
var carapace-ok = $false
try {
  mkdir -p -m 700 $carapace-state 2>/dev/null
  set carapace-ok = (and (path:is-dir (path:join $carapace-base carapace)) (path:is-dir (path:join $carapace-base carapace state)) (path:is-dir $carapace-scope) (path:is-dir $carapace-state) (== (os:stat $carapace-scope)[sys][uid] $carapace-uid) (== (os:stat $carapace-state)[sys][uid] $carapace-uid))
} catch { }
if $carapace-ok {`

var elvishSuffix = `} else {
  set carapace-state = ""
}`

var xonshPrefix = fmt.Sprintf(`import os
carapace_base = os.environ.get('XDG_RUNTIME_DIR') or __import__('tempfile').gettempdir()
carapace_scope = os.path.join(carapace_base, '%v', str(os.getuid()))
carapace_state = os.path.join(carapace_scope, str(os.getpid()))
carapace_ok = True
try:
    os.makedirs(carapace_state, mode=0o700, exist_ok=True)
    if os.path.islink(os.path.join(carapace_base, '%v')) or os.path.islink(os.path.join(carapace_base, 'carapace')) or os.path.islink(carapace_scope) or os.path.islink(carapace_state) or os.stat(carapace_state).st_uid != os.getuid() or os.stat(carapace_scope).st_uid != os.getuid():
        carapace_ok = False
except Exception:
    carapace_ok = False
if carapace_ok:`, Scope, Scope)

var xonshSuffix = `else:
    carapace_state = ''
carapace_env['CARAPACE_SHELL_STATE'] = carapace_state`
