Set Shell "bash"
Source "../bash.tape"
Type "example >/dev/null "
Wait+Screen /dev.null/
WaitStable @250ms
Tab@1 2
Type "q"
Type "ac"
WaitStable @250ms
Tab@1
WaitStable @250ms
Wait+Screen /\$\ example\ >\/dev\/null\ qac/
