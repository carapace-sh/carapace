Set Shell "nu"
Source "../nushell.tape"
Type "example modifier --nospace o"
Wait+Screen /--nospace o/
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /\$\ example\ modifier\ \-\-nospace\ one,/
