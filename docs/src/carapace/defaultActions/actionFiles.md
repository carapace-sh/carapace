# ActionFiles

[`ActionFiles`] completes files with optional suffix filtering.

By default, hidden entries appear only when the current path component starts with a dot.
Set `CARAPACE_GLOBDOTS=1` or `CARAPACE_GLOBDOTS=true` to include them without typing the dot.

```go
carapace.ActionFiles(".md", "go.mod", "go.sum"),
```

![](./actionFiles.cast)


[`ActionFiles`]:https://pkg.go.dev/github.com/carapace-sh/carapace#ActionFiles
