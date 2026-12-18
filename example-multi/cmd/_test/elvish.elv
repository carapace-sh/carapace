use path
use os
use builtin
use runtime
use str
put example-multi identify convert | each {|c|
    set edit:completion:arg-completer[$c] = {|@arg|
        var carapace-state = (path:join "/run/user/1000" carapace state (to-string (num (id -u))) (to-string (num $pid)))
        try {
          var carapace-ctx = (runtime:context)
          mkdir -p -m 700 $carapace-state 2>/dev/null
        
          print (str:join "\n" $carapace-ctx[aliases]) > (path:join $carapace-state aliases)
          print (str:join "\n" $carapace-ctx[builtins]) > (path:join $carapace-state builtins)
          print (str:join "\n" $carapace-ctx[functions]) > (path:join $carapace-state functions)
          print (str:join "\n" $carapace-ctx[jobs]) > (path:join $carapace-state jobs)
          print (str:join "\n" $carapace-ctx[variables]) > (path:join $carapace-state variables)
        } catch { }
                with [E:CARAPACE_STATE_DIR = $carapace-state] { example-multi $c _carapace elvish (all $arg) } | from-json | each {|completion|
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

