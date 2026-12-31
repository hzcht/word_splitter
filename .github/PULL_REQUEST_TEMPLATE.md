## Summary

<!-- What changed and why. Link the issue if one exists. -->

## Checks

- [ ] `gofumpt -l .` is empty
- [ ] `go vet ./...`
- [ ] `go test ./... -count=1`
- [ ] `go test -race ./...` (where cgo is available)
- [ ] `golangci-lint run`, `govulncheck ./...`, `gosec ./...`
- [ ] `TestGoldenListFull` updated with a written reason if output changed
- [ ] `CHANGELOG.md` / README updated for user-visible changes
