Set Shell "pwsh"
Source "../powershell.tape"
Type "example modifier --noprefix one"
Wait+Screen /--noprefix one/
WaitStable @250ms
Tab@1 2
Enter
WaitStable @500ms
Wait+Screen /PS>\ example\ modifier\ \-\-noprefix\ one\-\-\-/
