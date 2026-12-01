Set Shell "pwsh"
Source "../powershell.tape"
Type "example modifier --nospace o"
Wait+Screen /--nospace o/
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /PS>\ example\ modifier\ \-\-nospace\ 'one,'/
