# Security policy

The command-line tool processes local files and does not open network
connections. `tools/fetchdicts` downloads only URLs explicitly passed by the
user.

If you find a vulnerability (for example, a path-handling issue, a panic on
untrusted input, or a dependency risk), please report it privately through the
repository's **Security → Report a vulnerability** form rather than a public
issue. Include a minimal input, the affected command and version.

Release binaries are built with the patched Go toolchain declared in
`go.mod`; run `govulncheck ./...` and `gosec ./...` before publishing a release.
