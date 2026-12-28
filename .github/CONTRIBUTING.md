# Contributing

**Suggest a source.** [Open an issue](https://github.com/deproxy-io/free-proxy-list/issues) with a link to a public proxy list. Its repository needs an open licence.

**Report your IP address.** If your address is listed and shouldn't be, open an issue and we'll remove it.

**Improve the checker.** The code is in [`checker`](../checker). Run `go vet ./... && go test ./...` there before you open a pull request.

Please don't edit the files in `proxies` or `assets`. Each update replaces them.
