Set Shell "elvish"
Source "../elvish.tape"
Type "example "
Wait+Screen /(?m)example/
WaitStable @250ms
Tab@1
Enter
WaitStable @500ms
Wait+Screen /\$\ example\ action/
