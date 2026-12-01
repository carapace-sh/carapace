Set Shell "pwsh"
Source "../powershell.tape"
Type "example >/dev/null "
Wait+Screen /dev.null/
WaitStable @250ms
Tab@1
Type "ac"
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /PS>\ example\ >\/dev\/null\ action/
