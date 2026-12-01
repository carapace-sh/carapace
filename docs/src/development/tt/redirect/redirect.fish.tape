Set Shell "fish"
Source "../fish.tape"
Type "example >/dev/null "
Wait+Screen /dev.null/
WaitStable @250ms
Tab@1 3
WaitStable @250ms
Wait+Screen /\$\ example\ >\/dev\/null/
