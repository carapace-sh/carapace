Set Shell "xonsh"
Source "../xonsh.tape"
Type `example action embeddedP1 "embeddedP2 w"i`
Wait+Screen /embeddedP2/
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /embeddedP2\ with\ space/
