Set Shell "fish"
Source "../fish.tape"
Type "example "
Wait+Screen /(?m)example/
WaitStable @250ms
Tab@1 3
WaitStable @250ms
Wait+Screen /subcommand\ \ \ \ \(subcommand\ example\)/
