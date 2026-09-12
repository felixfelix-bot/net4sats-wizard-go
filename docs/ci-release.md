# CI pipeline

The wizard builds and ships from GitHub Actions. Workflows live in
`.github/workflows/`.

## CI (`ci.yml`) — every PR and every push to `main`

| step | what it proves |
|------|----------------|
| `go vet ./...` | static analysis from the stock toolchain |
| `go test -race ./...` | full test suite, race detector on |
| version smoke | builds with `-ldflags "-X main.version=ci-smoke"`, runs the binary's `--version`, asserts the exact banner `net4sats-wizard ci-smoke` |
| golangci-lint (latest) | lint with action defaults (no local config — keep it that way unless a finding forces a scoped rule) |

The version smoke is the CI-level guard for the ldflags contract pinned by
`version_test.go`: if someone breaks `-X main.version` wiring, the banner
stops matching and CI goes red.

### Local version smoke (no CI needed)

```sh
go build -ldflags "-s -w -X main.version=0.0.0-local" -o dist/net4sats-wizard .
./dist/net4sats-wizard --version   # → net4sats-wizard 0.0.0-local
```

A plain `go build` (no ldflags) reports `net4sats-wizard dev`.
