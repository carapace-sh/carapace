# Removable

[`Removable`] marks the trailing character of matching values as structural.
Implies [`NoSuffix`] for the given characters.

```go
carapace.ActionValuesDescribed(
	"user@", "the trailing `@` is removable",
	"admin@", "the trailing `@` is removable",
	"localhost", "no structural suffix",
).Removable('@')
```

![](./removable.cast)

> Shells without native support ignore the marker and keep the internally handled suffix behavior.

[`Removable`]: https://pkg.go.dev/github.com/carapace-sh/carapace#Action.Removable
[`NoSuffix`]: ./noSuffix.md
