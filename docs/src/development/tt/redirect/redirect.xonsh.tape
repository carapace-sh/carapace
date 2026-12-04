Set Shell "xonsh"
Source "../xonsh.tape"
Type "example >/dev/null "
Wait+Screen /dev.null/
WaitStable @250ms
Tab@1 2
Enter
WaitStable @500ms
Wait+Screen /dev.null/
