package main

import "testing"

// The wizard binary must answer --version so operators (and the release
// pipeline) can tell which build they are holding. The version value is
// injected at build time via:
//
//	go build -ldflags "-X main.version=<version>" -o net4sats-wizard .
//
// goreleaser (see .goreleaser.yaml) passes the git tag; local `go build`
// leaves the default "dev". These tests pin the argument contract and the
// output format; the ldflags path itself is exercised by the CI smoke step
// which builds with an injected version and runs the binary.

func TestIsVersionRequest(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"no args", nil, false},
		{"empty args", []string{}, false},
		{"long flag", []string{"--version"}, true},
		{"short single-dash form", []string{"-version"}, true},
		{"flag after other args", []string{"--foo", "--version"}, true},
		{"flag with extra args after", []string{"--version", "--extra"}, true},
		{"unrelated flag", []string{"--help"}, false},
		{"lookalike is not exact match", []string{"--verbose"}, false},
		{"positional arg", []string{"router.example"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isVersionRequest(c.args); got != c.want {
				t.Errorf("isVersionRequest(%q) = %v, want %v", c.args, got, c.want)
			}
		})
	}
}

func TestVersionString(t *testing.T) {
	// The banner must be a single grep-able line: "<name> <version>".
	// The same `version` package-level var is what -ldflags "-X main.version=…"
	// overwrites, so mutating it here proves the injected path renders.
	orig := version
	defer func() { version = orig }()

	version = "dev"
	if got, want := versionString(), "net4sats-wizard dev"; got != want {
		t.Errorf("versionString() default = %q, want %q", got, want)
	}

	version = "1.2.3"
	if got, want := versionString(), "net4sats-wizard 1.2.3"; got != want {
		t.Errorf("versionString() injected = %q, want %q", got, want)
	}
}
