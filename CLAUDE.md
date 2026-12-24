# CLAUDE.md

Guidance for Claude Code (and other AI agents) working in this repository.
Read `DESIGN.md` for the architecture and `CONTRIBUTING.md` for contribution rules.

## Project

Open-source MCP server in Go for the Proxmox family (PVE, PBS): a single binary,
`cmd/proxmox-mcp`, with products plugged in as descriptors. Transport is stdio only for now (no HTTP).
Prebuilt binaries are released via GitHub Actions.

## Hard rules

1. **English only.** All code, comments, identifiers, docs, commit messages, and test data are in English.
   (Conversations with the maintainer may be in another language; nothing of that leaks into the repo.)
2. **Nothing corporate or private in this repo.** No real hostnames, domains, IPs, usernames, tokens,
   ticket keys, internal tool names, or captured real-system output. Use `example.com`, `192.0.2.x`,
   synthetic fixtures. If unsure whether something is private, leave it out and ask.
3. **The MCP server never owns a Proxmox credential.** No flag/env/config for a token in the server.
   The token comes from the caller: the env of the agent-spawned process. A product without a token is disabled.
   Never log, cache, or echo tokens. See DESIGN.md section 3.
4. **Read-only by default.** Mutating operations are gated behind explicit write mode.
5. Do not hardcode upstream hosts; respect the upstream allow-list.

## Architecture rules (summary)

- Layers: `controller → service → repo(interface)`; implementations in `internal/repo/<impl>/`; reusable
  libraries in `pkg/` (no imports from `internal/`, no MCP types).
- `internal/repo/<name>.go` = interface only. `internal/repo/<impl>/repo.go` = constructor + struct;
  methods in separate files per concern.
- Services are split by entity (node, vm, disk, cluster, pool, sdn, acl, ceph, ...).
- Products (pve/pbs) are descriptors over a shared core; never copy-paste logic between products.
- The design is pure pass-through (product + method + path + JSON params, validated by the generated route
  catalog). Do not add per-endpoint typed tools or structs; with ~1000 endpoints that is unmaintainable.
- Controllers are thin input adapters. Do not add an HTTP transport until the maintainer asks.
- All models in `internal/models/`.
- Auth and standard errors (`mcp: access denied`, `mcp: pve: token needed`, ...) live in `internal/middleware`.
- `cmd/*/main.go` is wiring only.

## Workflow

- Before coding a non-trivial change, check DESIGN.md `OPEN` items; do not silently decide them — ask.
- Run `make test` and `make lint` before declaring work done; report failures honestly.
- Keep changes small and focused; update DESIGN.md when behaviour or architecture changes.
- Prefer the standard library; justify each new dependency.
- Tests: synthetic data only; security paths (missing token, write gate, redaction) must be tested.
- Do not run anything against a real Proxmox host unless the maintainer explicitly asks and provides a target.
- Do not commit, push, or tag unless asked.
