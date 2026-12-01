Set Shell "nu"
Source "../nushell.tape"
Type "example o> /dev/null "
Wait+Screen /dev.null/
WaitStable @250ms
Tab@1
Enter
WaitStable @500ms
Wait+Screen /\$\ example\ o>\ \/dev\/null/
