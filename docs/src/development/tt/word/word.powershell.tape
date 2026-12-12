Set Shell "pwsh"
Source "../powershell.tape"
Type "example "
Wait+Screen /(?m)example/
WaitStable @250ms
Tab@1
Type "ac"
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /PS>\ example\ action\ ac/
