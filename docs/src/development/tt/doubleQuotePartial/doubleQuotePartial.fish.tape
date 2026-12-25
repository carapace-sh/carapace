Set Shell "fish"
Source "../fish.tape"
Type `example action embeddedP1 "embeddedP2 w"i`
Wait+Screen /embeddedP2/
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /\$\ example\ action\ embeddedP1\ "embeddedP2\ w"ith\\\ space/
