Set Shell "fish"
Source "../fish.tape"
Type `example "ac"`
Wait+Screen /example "ac"/
WaitStable @250ms
Tab@1
Wait+Screen /example "action"/
WaitStable @250ms
Wait+Screen /\$\ example\ "action"/
