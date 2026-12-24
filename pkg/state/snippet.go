package state

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
)

// Scope is the directory below the runtime location under which
// per-user, per-pid state directories are created:
// <runtime>/<Scope>/<uid>/<pid>. Companion snippets are expected to
// use the same layout, as Prune removes stale directories within it.
const Scope = "carapace/state"

// Setup returns shell code that creates the per-pid state directory
// (<base>/<Scope>/<uid>/<pid>) below the runtime base validated at
// generation time and writes the given standard state items as state
// files. An empty fragment is returned when no validated base exists,
// so consumers omit the state block entirely. An error is returned
// for unsupported shells, for items the shell does not provide, and
// when no items are given (regardless of whether a base exists).
// Duplicate items are written once, like the CARAPACE_STATE selection.
func Setup(shell string, items ...string) (string, error) {
	producers, ok := shellProducers[shell]
	if !ok {
		return "", fmt.Errorf("unsupported shell %q", shell)
	}
	content := make([]string, 0, len(items))
	for _, item := range items {
		statement, ok := producers[item]
		if !ok {
			return "", fmt.Errorf("shell %v does not provide state item %q", shell, item)
		}
		if slices.Contains(content, statement) {
			continue
		}
		content = append(content, statement)
	}
	if len(content) == 0 {
		return "", fmt.Errorf("no state items for shell %v", shell)
	}
	return Snippet(shell, strings.Join(content, "\n"))
}

// Snippet returns shell code that creates the per-pid state directory
// (<base>/<Scope>/<uid>/<pid>) below the runtime base validated at
// generation time. An empty fragment is returned when no validated
// base exists, so consumers omit the state block entirely. The
// fragments never touch the environment; consumers pass
// CARAPACE_STATE_DIR explicitly, reading the dialect's path
// variable:
//
//   - bash, bash-ble, oil, zsh: $_carapace_state
//   - fish: $_carapace_state
//   - nushell: $carapace_state, for with-env usage
//   - elvish: $carapace-state, requires the consumer to emit "use path", "use runtime" and "use str" before the fragment (elvish only allows `use` at the top level)
//   - xonsh: carapace_state
//
// The given content is dialect code writing the state files; it is
// placed where the state directory is known to be usable and must not
// carry leading indentation or be empty. The content only runs when
// the directory was created; on failure the consumer still passes the
// path variable and the read side (Value, Prune) rejects it, so
// completion degrades gracefully. Cleanup is left to Prune; snippets
// must not remove anything themselves.
func Snippet(shell, content string) (string, error) {
	base := Base()
	uid := Uid()
	if base == "" || uid == "" {
		return "", nil
	}
	if strings.TrimSpace(content) == "" {
		return "", fmt.Errorf("empty content")
	}
	switch shell {
	case "bash", "bash-ble", "oil", "zsh":
		return splice(posixPrefix(shlex.Escape(base, shlex.Bash), uid), content, posixSuffix, "  "), nil
	case "fish":
		return splice(fishPrefix(shlex.Escape(base, shlex.Fish), uid), content, fishSuffix, "  "), nil
	case "nushell":
		return splice(nushellPrefix(shlex.Escape(base, shlex.Nushell), uid), content, nushellSuffix, "  "), nil
	case "elvish":
		return splice(elvishPrefix(shlex.Escape(base, shlex.Elvish), uid), content, elvishSuffix, "  "), nil
	case "xonsh":
		return splice(xonshPrefix(shlex.Escape(base, shlex.Xonsh), uid), content, xonshSuffix, "    "), nil
	default:
		return "", fmt.Errorf("unsupported shell: %v", shell)
	}
}

// splice joins prefix, indented content and suffix into a fragment.
func splice(prefix, content, suffix, indent string) string {
	var b strings.Builder
	b.WriteString(prefix)
	if !strings.HasSuffix(prefix, "\n") {
		b.WriteString("\n")
	}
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

// scopeComponents holds the parts of Scope, so dialects embed the
// scope without duplicating the literal.
var scopeComponents = strings.Split(Scope, "/")

func posixPrefix(base, uid string) string {
	return fmt.Sprintf(`local _carapace_state="%v/%v/%v/$$"
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; then`, base, Scope, uid)
}

var posixSuffix = `fi`

func fishPrefix(base, uid string) string {
	return fmt.Sprintf(`set --local _carapace_state "%v/%v/%v/"$fish_pid
if mkdir -m 700 -p "$_carapace_state" 2>/dev/null`, base, Scope, uid)
}

var fishSuffix = `end`

func nushellPrefix(base, uid string) string {
	return fmt.Sprintf(`let carapace_state = ("%v" | path join %v %v %v ($nu.pid | into string))
try {
  mkdir $carapace_state
%v`, base, scopeComponents[0], scopeComponents[1], uid, nushellMode())
}

// nushellMode guards the state directory mode with an external chmod,
// which does not exist on windows: there the leaf relies on the ACLs
// inherited from the per-user base.
func nushellMode() string {
	if runtime.GOOS == "windows" {
		return ""
	}
	return "  ^chmod 700 $carapace_state\n"
}

var nushellSuffix = `} catch { }`

func elvishPrefix(base, uid string) string {
	return fmt.Sprintf(`var carapace-state = (path:join '%v' %v %v %v (to-string (num $pid)))
try {
  var carapace-ctx = (runtime:context)
  mkdir -p -m 700 $carapace-state
`, base, scopeComponents[0], scopeComponents[1], uid)
}

var elvishSuffix = `} catch { }`

func xonshPrefix(base, uid string) string {
	return fmt.Sprintf(`import os
carapace_state = os.path.join('%v', '%v', '%v', '%v', str(os.getpid()))
try:
    os.makedirs(carapace_state, mode=0o700, exist_ok=True)
`, base, scopeComponents[0], scopeComponents[1], uid)
}

var xonshSuffix = `except Exception:
    pass`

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
		Jobs:             `print -l ${${(k)jobtexts}/#/%} > "$_carapace_state/jobs" 2>/dev/null`, // jobtexts requires zsh >= 5.9
		Variables:        `print -l ${(ok)parameters} > "$_carapace_state/variables"`,
	},
	"fish": {
		Aliases:   `alias | string replace -r '^alias ' '' | string split -f1 " " > "$_carapace_state/aliases"`,
		Builtins:  `builtin --names > "$_carapace_state/builtins"`,
		Functions: `functions --all > "$_carapace_state/functions"`,
		Jobs:      `jobs 2>/dev/null | string replace -rf '^(\d+)\s+\S+\s+\S+\s+(running|stopped|suspended|continued).*' '%$1' > "$_carapace_state/jobs"`, // jobs table format requires fish >= 4; older fish yields no job entries
		Variables: `set --names > "$_carapace_state/variables"`,
	},
	"nushell": {
		Aliases:   `(scope aliases | get name | uniq | str join "\n") | save -f ($carapace_state | path join "aliases")`,
		Builtins:  `(help commands | where category != "" | get name | each { split row " " | first } | uniq  | str join "\n") | save -f ($carapace_state | path join "builtins")`,
		Functions: `(help commands | where category == "" | get name | each { split row " " | first } | uniq  | str join "\n") | save -f ($carapace_state | path join "functions")`,
		Variables: `(scope variables | get name | uniq | str join "\n") | save -f ($carapace_state | path join "variables")`,
	},
	"elvish": {
		Aliases:   `print (str:join "\n" $carapace-ctx[aliases]) > (path:join $carapace-state aliases)`,
		Builtins:  `print (str:join "\n" $carapace-ctx[builtins]) > (path:join $carapace-state builtins)`,
		Functions: `print (str:join "\n" $carapace-ctx[functions]) > (path:join $carapace-state functions)`,
		Jobs:      `print (str:join "\n" $carapace-ctx[jobs]) > (path:join $carapace-state jobs)`,
		Variables: `print (str:join "\n" $carapace-ctx[variables]) > (path:join $carapace-state variables)`,
	},
	"xonsh": {
		Aliases:   `with open(os.path.join(carapace_state, 'aliases'), 'w') as f: f.write('\n'.join(__xonsh__.aliases.keys()))`,
		Builtins:  `with open(os.path.join(carapace_state, 'builtins'), 'w') as f: f.write('\n'.join(sorted(set(vars(__xonsh__.builtins).keys()) | set(dir(__import__('builtins'))))))`,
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
