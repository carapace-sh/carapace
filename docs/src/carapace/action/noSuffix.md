# NoSuffix

[`NoSuffix`] disables space suffix for given character(s).

```go
carapace.ActionValues(
	"one,",
	"two/",
	"three",
).NoSuffix(',', '/')
```

![](./nosuffix.cast)

[`NoSuffix`]: https://pkg.go.dev/github.com/carapace-sh/carapace#Action.NoSuffix
