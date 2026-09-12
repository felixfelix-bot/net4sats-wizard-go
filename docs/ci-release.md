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

## Release (`release.yml`) — every `v*` tag

`git tag v0.8.0 && git push origin v0.8.0` triggers goreleaser
(`.goreleaser.yaml`, v2):

- cross-builds `net4sats-wizard` for **linux / windows / darwin on
  amd64 + arm64** (CGO disabled, `-trimpath`, `-s -w`,
  `-X main.version=<tag>`),
- archives as tar.gz (zip on windows) named
  `net4sats-wizard_<version>_<Os>_<arch>.tar.gz`,
- emits a single **`SHA256SUMS`** (sha256) over all archives and attaches
  everything to the GitHub release,
- prints `SHA256SUMS` into the run summary (visible via `gh run view`)
  so "checksums present" is checkable without downloading,
- generates the changelog from commits, excluding `docs:`/`test:`/`chore:`.

### Verifying a release locally

```sh
gh release download <tag> --pattern 'SHA256SUMS' --pattern 'net4sats-wizard_<tag>*'
sha256sum -c --ignore-missing SHA256SUMS
./net4sats-wizard_<tag>_Linux_x86_64/net4sats-wizard --version   # → net4sats-wizard <tag>
```

## History

`release/SHA256SUMS` in the repo root is the **manual** checksum sheet
from the pre-CI hand-rolled releases (kept for provenance). New releases
are goreleaser-only; their `SHA256SUMS` lives on the GitHub release, not
in the tree.
