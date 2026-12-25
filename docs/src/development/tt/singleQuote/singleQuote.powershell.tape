Set Shell "pwsh"
Source "../powershell.tape"
Type `example 'ac'`
Wait+Screen /example 'ac'/
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /PS>\ example\ action/
