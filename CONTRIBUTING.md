# Contributing

Thanks for your interest! This project provides a single MCP server (`proxmox-mcp`) for the Proxmox
product family: Proxmox VE and Proxmox Backup Server. Read [DESIGN.md](DESIGN.md) first; it explains the architecture and
the security model.

## Ground rules

- **English only**: code, comments, identifiers, commit messages, issues, PRs, docs.
- **Nothing organization-specific.** Do not commit real hostnames, domains, IP addresses, tokens, realm or
  user names, VM names, ticket references, or logs/fixtures captured from a real system.
  Use `example.com`, `192.0.2.0/24`, `user@pve!token` style placeholders and synthetic data.
- **Credentials never live in the server.** Do not add any option that stores or defaults a Proxmox API token.
  See the security model in DESIGN.md. PRs that weaken it will be declined.

## Development setup

Requirements: Go (version in `go.mod`), `golangci-lint`, `make`.

```
make build      # builds ./bin/proxmox-mcp
make test       # go test -race ./...
make lint       # golangci-lint run
```

Integration tests against a real Proxmox instance are opt-in (`-tags integration`) and are never run in CI.

## Architecture rules

- Layers: `controller → service → repo`, with reusable libraries in `pkg/`. Dependencies point inward only.
- `internal/repo/<name>.go` contains only the interface; implementations live in `internal/repo/<impl>/`
  (`repo.go` = constructor + struct, methods split into files by concern).
- Services are split by entity (node, vm, disk, cluster, pool, sdn, acl, ceph, ...).
- All domain models live in `internal/models/`.
- `pkg/` must not import `internal/` or any MCP code.
- Authentication and standard error responses go through middleware, not ad-hoc checks in handlers.

## Code style

- `gofmt`/`goimports`, `go vet`, and `golangci-lint` must pass.
- Wrap errors with context (`fmt.Errorf("get node status: %w", err)`); no panics for control flow.
- Pass `context.Context` as the first parameter of anything doing I/O.
- Never log tokens or full `Authorization` headers; use the redaction helpers.
- Comments explain *why*, are written in English, and exported identifiers have doc comments.
- Keep dependencies minimal; justify every new one in the PR description.

## Tests

- New behaviour needs tests. Security-relevant paths (missing token, write gate, upstream allow-list,
  secret redaction) must have explicit tests.
- Fixtures must be synthetic or fully sanitized.

## Commits and pull requests

- Small, focused PRs. One logical change per PR.
- Commit messages: imperative mood, short subject (≤ 72 chars), body explains why. Conventional Commits
  prefixes (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`) are welcome.
- Fill in the PR template: what changed, why, how it was tested.
- Update DESIGN.md when you change architecture or security behaviour.
- Sign off your commits (`git commit -s`) to certify the [DCO](https://developercertificate.org/).

## Reporting security issues

Do not open a public issue for vulnerabilities. Use the repository's private security advisory
(GitHub → Security → Report a vulnerability).

## License

By contributing, you agree that your contributions are licensed under the project license
(`OPEN`: to be chosen before the first release; Apache-2.0 or MIT proposed).
