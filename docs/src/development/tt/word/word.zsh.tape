Set Shell "zsh"
Source "../zsh.tape"
Type "example "
Wait+Screen /(?m)example/
WaitStable @250ms
Tab@1 2
Enter
WaitStable @500ms
Wait+Screen /example\ action/
