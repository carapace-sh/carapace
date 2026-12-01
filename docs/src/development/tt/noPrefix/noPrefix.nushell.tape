Set Shell "nu"
Source "../nushell.tape"
Type "example modifier --noprefix one"
Wait+Screen /--noprefix one/
WaitStable @250ms
Tab@1 2
Enter
WaitStable @500ms
Wait+Screen /\$\ example\ modifier\ \-\-noprefix\ one\-\-\-/
