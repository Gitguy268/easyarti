# Contributing

Thanks for helping with easyarti.

By taking part you agree to the [Code of Conduct](CODE_OF_CONDUCT.md). Report security problems privately: see [SECURITY.md](SECURITY.md).

## Check your change

```sh
gofmt -l .
go vet ./...
go test -race ./...
```

## Good to know

- The proxy must stay on the loopback address only.
- Keep a pull request to one change and say why you made it.
