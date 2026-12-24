# Contributing

Before opening a pull request, run:

```
gofmt -l .
go vet ./...
go test ./...
go run ./cmd/rwa-spec vectors verify
```

`gofmt` must print nothing. Do not edit existing files in `vectors/` or the type strings in `eip712/`:
that needs a new major version. See [VERSIONING.md](VERSIONING.md).
