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
//   - elvish: assigns $carapace-state, requires "use path" (path:is-dir check)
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
		return splice(nushellPrefix, content, "", ""), nil
	case "elvish":
		return splice(elvishPrefix, content, "", ""), nil
	case "xonsh":
		return splice(xonshPrefix, content, xonshSuffix, ""), nil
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

var posixPrefix = fmt.Sprintf(`local _carapace_state="${XDG_RUNTIME_DIR:-${TMPDIR:-/tmp}}/%v/${UID:-$(id -u)}/$$"
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null && [ -O "$_carapace_state" ] && [ ! -L "$_carapace_state" ]; then
  export CARAPACE_SHELL_STATE="$_carapace_state"`, Scope)

var posixSuffix = `else
  unset CARAPACE_SHELL_STATE
fi`

var fishPrefix = fmt.Sprintf(`set --local _carapace_base ""
if set -q XDG_RUNTIME_DIR; and test -d "$XDG_RUNTIME_DIR"; and test -O "$XDG_RUNTIME_DIR"; and not test -L "$XDG_RUNTIME_DIR"
  set _carapace_base "$XDG_RUNTIME_DIR"
else
  set _carapace_base (set -q TMPDIR; and echo $TMPDIR; or echo /tmp)
end
set --local _carapace_state "$_carapace_base/%v/"(id -u)"/"(string replace -r '.*\.' '' -- %%self)
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; and test -O "$_carapace_state"; and not test -L "$_carapace_state"
  set --local --export CARAPACE_SHELL_STATE "$_carapace_state"`, Scope)

var fishSuffix = `else
  set -e CARAPACE_SHELL_STATE
end`

var nushellPrefix = fmt.Sprintf(`let carapace_state = (if (($env.XDG_RUNTIME_DIR? | default "") != "") and (($env.XDG_RUNTIME_DIR | path type) == "dir") {
  $env.XDG_RUNTIME_DIR
} else {
  ($env.TMPDIR? | default '/tmp')
} | path join %v (id -u | into string) ($nu.pid | into string))
mkdir $carapace_state`, strings.Join(strings.Split(Scope, "/"), " "))

var elvishPrefix = fmt.Sprintf(`var carapace-state = (if (and (has-env XDG_RUNTIME_DIR) (path:is-dir $E:XDG_RUNTIME_DIR)) { path:join $E:XDG_RUNTIME_DIR %v (to-string (num (id -u))) (to-string (num $pid)) } else { path:join (if (has-env TMPDIR) { get-env TMPDIR } else { put /tmp }) %v (to-string (num (id -u))) (to-string (num $pid)) })
mkdir -p -m 700 $carapace-state`, strings.ReplaceAll(Scope, "/", " "), strings.ReplaceAll(Scope, "/", " "))

var xonshPrefix = fmt.Sprintf(`carapace_state = os.path.join(os.environ.get('XDG_RUNTIME_DIR') or __import__('tempfile').gettempdir(), '%v', '%v', str(os.getuid()), str(os.getpid()))
os.makedirs(carapace_state, mode=0o700, exist_ok=True)`, strings.Split(Scope, "/")[0], strings.Split(Scope, "/")[1])

var xonshSuffix = `carapace_env['CARAPACE_SHELL_STATE'] = carapace_state`
