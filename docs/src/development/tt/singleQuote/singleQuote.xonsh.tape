Set Shell "xonsh"
Source "../xonsh.tape"
Type `example 'ac'`
Wait+Screen /example 'ac'/
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /action\ example/
