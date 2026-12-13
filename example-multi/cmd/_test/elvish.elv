use path
use os
use builtin
var carapace-state = (path:join "/run/user/1000" carapace state (to-string (num (id -u))) (to-string (num $pid)))
var carapace-ok = $false
try {
  mkdir -p -m 700 $carapace-state 2>/dev/null
  set carapace-ok = $true
} catch { }
if $carapace-ok {
  print (keys $builtin: | to-lines | slurp) > (path:join $carapace-state builtins)
}
put example-multi identify convert | each {|c|
    set edit:completion:arg-completer[$c] = {|@arg|
        with [E:CARAPACE_SHELL_STATE = $carapace-state] { example-multi $c _carapace elvish (all $arg) } | from-json | each {|completion|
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
    }
}

