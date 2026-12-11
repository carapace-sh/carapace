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
//   - bash, bash-ble, oil, zsh: assigns and exports CARAPACE_SHELL_STATE
//     as a function-local variable ($_carapace_state remains available)
//   - fish: exports CARAPACE_SHELL_STATE ($_carapace_state)
//   - nushell: assigns $carapace_state, for with-env usage
//   - elvish: assigns $carapace-state, requires "use path" (requires it
//     for the path:is-dir check)
//   - xonsh: assigns carapace_state and carapace_env['CARAPACE_SHELL_STATE']
//
// When the directory cannot be created safely, CARAPACE_SHELL_STATE is
// unset or left empty, so completion degrades gracefully. Cleanup is
// left to Prune; snippets must not remove anything themselves.
func Snippet(shell string) (string, error) {
	switch shell {
	case "bash", "bash-ble", "oil", "zsh":
		return posixSnippet, nil
	case "fish":
		return fishSnippet, nil
	case "nushell":
		return nushellSnippet, nil
	case "elvish":
		return elvishSnippet, nil
	case "xonsh":
		return xonshSnippet, nil
	default:
		return "", fmt.Errorf("unsupported shell: %v", shell)
	}
}

var posixSnippet = fmt.Sprintf(`local _carapace_state="${XDG_RUNTIME_DIR:-${TMPDIR:-/tmp}}/%[1]v/${UID:-$(id -u)}/$$"
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null && [ -O "$_carapace_state" ] && [ ! -L "$_carapace_state" ]; then
  export CARAPACE_SHELL_STATE="$_carapace_state"
else
  unset CARAPACE_SHELL_STATE
fi`, Scope)

var fishSnippet = fmt.Sprintf(`set --local _carapace_base ""
if set -q XDG_RUNTIME_DIR; and test -d "$XDG_RUNTIME_DIR"; and test -O "$XDG_RUNTIME_DIR"; and not test -L "$XDG_RUNTIME_DIR"
  set _carapace_base "$XDG_RUNTIME_DIR"
else
  set _carapace_base (set -q TMPDIR; and echo $TMPDIR; or echo /tmp)
end
set --local _carapace_state "$_carapace_base/%[1]v/"(id -u)"/"(string replace -r '.*\.' '' -- %%self)
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; and test -O "$_carapace_state"; and not test -L "$_carapace_state"
  set --local --export CARAPACE_SHELL_STATE "$_carapace_state"
else
  set -e CARAPACE_SHELL_STATE
end`, Scope)

var nushellSnippet = fmt.Sprintf(`let carapace_state = (if (($env.XDG_RUNTIME_DIR? | default "") != "") and (($env.XDG_RUNTIME_DIR | path type) == "dir") {
  $env.XDG_RUNTIME_DIR
} else {
  ($env.TMPDIR? | default '/tmp')
} | path join %[2]v (id -u | into string) ($nu.pid | into string))
mkdir $carapace_state`, Scope, strings.Join(strings.Split(Scope, "/"), " "))

var elvishSnippet = fmt.Sprintf(`var carapace-state = (if (and (has-env XDG_RUNTIME_DIR) (path:is-dir $E:XDG_RUNTIME_DIR)) { path:join $E:XDG_RUNTIME_DIR %[2]v (to-string (num (id -u))) (to-string (num $pid)) } else { path:join (if (has-env TMPDIR) { get-env TMPDIR } else { put /tmp }) %[2]v (to-string (num (id -u))) (to-string (num $pid)) })
mkdir -p -m 700 $carapace-state`, Scope, strings.ReplaceAll(Scope, "/", " "))

var xonshSnippet = fmt.Sprintf(`carapace_state = os.path.join(os.environ.get('XDG_RUNTIME_DIR') or __import__('tempfile').gettempdir(), '%[2]v', '%[3]v', str(os.getuid()), str(os.getpid()))
os.makedirs(carapace_state, mode=0o700, exist_ok=True)
carapace_env['CARAPACE_SHELL_STATE'] = carapace_state`, Scope, strings.Split(Scope, "/")[0], strings.Split(Scope, "/")[1])
