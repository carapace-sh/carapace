Set Shell "elvish"
Source "../elvish.tape"
Type `example action embeddedP1 embeddedP2" "with" "`
Wait+Screen /embeddedP2/
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /\$\ example\ action\ embeddedP1\ "embeddedP2\ with\ space"/
