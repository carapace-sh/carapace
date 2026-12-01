Set Shell "osh"
Source "../oil.tape"
Type "example modifier --noprefix one"
Wait+Screen /--noprefix one/
WaitStable @250ms
Tab@1 2
Enter
WaitStable @500ms
