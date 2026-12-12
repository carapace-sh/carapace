Set Shell "xonsh"
Source "../xonsh.tape"
Type `example special "p`
Wait+Screen /special "p/
WaitStable @250ms
Tab@1
Enter
WaitStable @500ms
Wait+Screen /\$\ example\ special\ "p/
