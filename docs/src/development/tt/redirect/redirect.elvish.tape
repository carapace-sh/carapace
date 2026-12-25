Set Shell "elvish"
Source "../elvish.tape"
Type "example >/dev/null "
Wait+Screen /dev.null/
WaitStable @250ms
Tab@1
Enter
WaitStable @500ms
Wait+Screen /\$\ example\ >\/dev\/null\ action/
