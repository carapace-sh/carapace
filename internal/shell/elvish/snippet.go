// Package elvish provides elvish completion
package elvish

import (
	"fmt"
	"runtime"
	"strings"

	shlex "github.com/carapace-sh/carapace-shlex/v2"
	cstate "github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/uid"
	"github.com/spf13/cobra"
)

// stateCall returns the state imports (top level, elvish only allows
// `use` there), the state fragment (to embed into the completion
// function so it is captured on every completion) and the carapace
// call wrapped into its environment, all empty when no state is
// selected.
func stateCall(call string) (string, string, string) {
	fragment, err := cstate.SetupSelected("elvish")
	if err != nil || fragment == "" {
		return "", "", call
	}
	return "use path\nuse runtime\nuse str\n", fragment, fmt.Sprintf("with [E:CARAPACE_STATE_DIR = $carapace-state] { %v }", call)
}

// Snippet creates the elvish completion script.
func Snippet(cmd *cobra.Command) string {
	return SnippetSingle(cmd.Name(), false)
}

// SnippetMulti creates a multi-completer elvish completion script.
func SnippetMulti(names []string, defaultName string, snippetFuncs string) string {
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, shlex.Quote(name, shlex.Elvish))
	}
	windowsSnippet := ""
	if runtime.GOOS == "windows" {
		windowsSnippet = "\n    set edit:completion:arg-completer[$c.exe] = $edit:completion:arg-completer[$c]\n"
	}
	call := fmt.Sprintf("%v $c _carapace elvish (all $arg)", shlex.Quote(uid.Executable(), shlex.Elvish))
	imports, fragment, call := stateCall(call)
	return fmt.Sprintf(`%[5]v%[7]vput %[3]v | each {|c|
    set edit:completion:arg-completer[$c] = {|@arg|
%[6]v        %[2]v | from-json | each {|completion|
    		put $completion[Messages] | all (one) | each {|m|
    			edit:notify (styled "error: " red)$m
    		}
    		if (not-eq $completion[Usage] "") {
    			edit:notify (styled "usage: " $completion[DescriptionStyle])$completion[Usage]
    		}
    		put $completion[Candidates] | all (one) | peach {|c|
    			if (eq $c[Description] "") {
    		    	edit:complex-candidate $c[Value] &display=(styled $c[Display] $c[Style]) &code-suffix=$c[CodeSuffix]
    			} else {
    		    	edit:complex-candidate $c[Value] &display=(styled $c[Display] $c[Style])(styled " " $completion[DescriptionStyle]" bg-default")(styled "("$c[Description]")" $completion[DescriptionStyle]) &code-suffix=$c[CodeSuffix]
    			}
    		}
        }
    }%[4]v
}
`, defaultName, call, strings.Join(quoted, " "), windowsSnippet, snippetFuncs, cstate.Indent(strings.TrimRight(fragment, "\n"), "        ")+"\n", imports)
}

// SnippetSingle creates a single-command elvish completion script.
// When explicitCommand is true, the command name is included in the invocation
// (for multi-completer subcommands). When false, the executable is invoked
// without an explicit command (standalone mode).
func SnippetSingle(command string, explicitCommand bool) string {
	call := fmt.Sprintf("%v _carapace elvish (all $arg)", shlex.Quote(uid.Executable(), shlex.Elvish))
	if explicitCommand {
		call = fmt.Sprintf("%v %v _carapace elvish (all $arg)", shlex.Quote(uid.Executable(), shlex.Elvish), shlex.Quote(command, shlex.Elvish))
	}
	imports, fragment, invocation := stateCall(call)

	windowsSnippet := ""
	if runtime.GOOS == "windows" {
		windowsSnippet = fmt.Sprintf("\nset edit:completion:arg-completer[%v.exe] = $edit:completion:arg-completer[%v]\n", shlex.Quote(command+".exe", shlex.Elvish), shlex.Quote(command, shlex.Elvish))
	}

	return fmt.Sprintf(`%[4]vset edit:completion:arg-completer[%[1]v] = {|@arg|
%[5]v    %[2]v | from-json | each {|completion|
		put $completion[Messages] | all (one) | each {|m|
			edit:notify (styled "error: " red)$m
		}
		if (not-eq $completion[Usage] "") {
			edit:notify (styled "usage: " $completion[DescriptionStyle])$completion[Usage]
		}
		put $completion[Candidates] | all (one) | peach {|c|
			if (eq $c[Description] "") {
		    	edit:complex-candidate $c[Value] &display=(styled $c[Display] $c[Style]) &code-suffix=$c[CodeSuffix]
			} else {
		    	edit:complex-candidate $c[Value] &display=(styled $c[Display] $c[Style])(styled " " $completion[DescriptionStyle]" bg-default")(styled "("$c[Description]")" $completion[DescriptionStyle]) &code-suffix=$c[CodeSuffix]
			}
		}
    }
}%[3]v
`, shlex.Quote(command, shlex.Elvish), invocation, windowsSnippet, imports, cstate.Indent(strings.TrimRight(fragment, "\n"), "    ")+"\n")
}
