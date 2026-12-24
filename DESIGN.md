# Design

Status: **draft for discussion**. Items marked `OPEN` are not decided yet.

## 1. Goals

- One MCP server, one binary (`proxmox-mcp`), for the Proxmox product family:
  Proxmox VE (`pve`) and Proxmox Backup Server (`pbs`).
  Products are plugged in through a small descriptor; the core is shared.
- Open source from day one. The repository contains **nothing organization-specific**:
  no hostnames, domains, internal tools, ticket keys, credentials, or screenshots of private systems.
  Examples use `example.com` / RFC 5737 addresses (`192.0.2.0/24`).
- Usable by anyone with a Proxmox environment, so feedback comes from outside any single infrastructure.
- Prebuilt binaries are published by GitHub Actions (see section 9).

## 2. Non-goals

- Not a Proxmox management UI, not an IaC tool, not a secret store.
- No bundled credentials, no shared "service" account feature.
- **No HTTP transport during initial development** (stdio only). The layering keeps the door open
  (see section 6), but nothing HTTP-related is built until the core is stable.

## 3. Security model (the most important section)

**The credential belongs to the caller (the agent / its user), never to the MCP server.**

Rules:

1. The server has **no** configuration option, flag, or config-file key that holds a Proxmox API token.
   Configuration contains only non-secret data: upstream base URLs, which products are enabled, timeouts,
   CA file, the write-mode switch.
2. Transport is stdio: the agent spawns the server process and passes tokens through the process environment
   defined in the *agent's* MCP configuration (`PVE_API_TOKEN`, `PBS_API_TOKEN`).
   The process is private to that agent, so credentials are per-user by construction.
3. A product is **enabled only if its upstream URL and its token are both present**. No token → the product's
   tools are not registered at all; a call to a disabled product returns `error: mcp: <product>: token needed`.
4. Tokens are never logged, never included in errors or tool output, never written to disk.
5. Credentials are accessed through the `api.Credentials` interface, not from globals. In stdio mode the
   implementation reads the process environment once at startup; a future HTTP transport would supply an
   implementation that reads a per-request header without changing any other layer.
6. Upstream pinning: the server only talks to the configured base URLs. The agent cannot make it call an
   arbitrary host (SSRF protection); the API path is validated against the route catalog.
7. Upstream TLS verification is on by default. Custom CA via a CA-file option; `--insecure-skip-verify`
   exists but is loud (warning at startup and in tool output metadata). Many Proxmox installs use
   self-signed certificates, so a certificate-fingerprint pin option is also planned (`OPEN`).
8. **Areas** (section 5) limit the reachable API surface to what the operator enabled.
9. **Read-only by default.** Mutating calls (`POST/PUT/DELETE`) are rejected unless the operator enables
   write mode. `OPEN`: finer split (separate switch for destructive operations such as delete/destroy/rollback).

Standard error vocabulary (produced by middleware/services, identical for all products):

| Condition | Message |
|---|---|
| MCP-level access check failed | `error: mcp: access denied` |
| Product token absent | `error: mcp: pve: token needed` (same for `pbs`) |
| Upstream rejected token (401/403) | `error: mcp: pve: upstream denied` |
| Write attempted in read-only mode | `error: mcp: write disabled` |
| Unknown product / route | `error: mcp: unknown route` |

## 4. Why one binary

The supported products share the same API conventions: REST over HTTPS on `/api2/json`, `{"data": ...}` envelope,
form/JSON parameters, task ids (UPID) for long operations, and a published machine-readable schema
(`apidoc.js`, same format) for each product. What differs is small and fits a descriptor:

| Aspect | PVE | PBS |
|---|---|---|
| Default port | 8006 | 8007 |
| Token (`<PREFIX>_API_TOKEN`) | `user@realm!id=secret` (header `PVEAPIToken=`) | `user@realm!id:secret` (header `PBSAPIToken=`), **colon**; verified: the `=` form gets 401 |
| Schema | own `apidoc.js` | own `apidoc.js` |

Proxmox Mail Gateway (PMG) is **out of scope**: it has no API tokens (ticket + CSRF login only), which
cannot fit the "caller-owned static token" security model. Revisit only if PMG gains token support.

Consequences:

- A product is a **descriptor**: name, default port, auth scheme (header builder), embedded route catalog,
  Adding a product means adding a descriptor and a generated catalog, not a new binary.
- Single release artifact, single config format, single set of tools. An agent that manages PVE and its PBS
  backups needs one MCP entry, not two.
- Least privilege is preserved: a product with no token is simply not enabled.
- `OPEN`: several instances of the same product (two PVE clusters). Likely answer: named targets
  (`PVE_<NAME>_URL` / `PVE_<NAME>_API_TOKEN`) and a `target` tool argument. Not in the first milestone.

## 5. Proxy strategy: pure pass-through (decided)

Both products together expose roughly a thousand endpoints. Hand-written typed tools or structs per endpoint
are not viable: they cannot be maintained, would drift from Proxmox releases, and a long tool list floods the
agent's context. Therefore:

- The tool surface is **fixed and tiny**, independent of the number of endpoints. The request body is
  "product + method + API path + JSON params", forwarded as-is; the JSON response is returned mostly untouched.
- An embedded **route catalog**, generated from each product's `apidoc.js` (`go:generate`, committed, never
  edited by hand), provides:
  - validation of `method + path` before anything is sent upstream,
  - read/write classification of each route for the write gate,
  - discovery: the agent asks for routes by keyword and gets a handful of matches (path, method, description,
    parameters). The catalog is never dumped wholesale into the agent's context.
- Routes are grouped into **areas**, derived at load time from the path: the product plus the first two literal
  (non-`{placeholder}`) path segments, e.g. `/nodes/{node}/qemu/{vmid}` is in `pve/nodes/qemu`,
  `/cluster/ha/groups` in `pve/cluster/ha`, `/storage/{storage}` in `pve/storage`. An area spec enables its
  whole subtree (`pve/nodes` covers `pve/nodes/qemu`, ...). PVE yields about 70 areas.
  - Search without a query lists areas with a one-line description; search with a query works inside an area.
    The agent goes top-down (area, then route) instead of guessing keywords across ~1000 routes.
  - The operator can restrict the server to chosen areas (`--areas pve/nodes,pve/storage,pbs/datastore`).
    Routes outside the enabled areas are unreachable. This narrows the task for the agent and is also a
    least-privilege control (see section 3).
- Tools (product is an argument limited to the enabled products):
  - `proxmox_api_search` — find routes by keyword, results are capped and paged.
  - `proxmox_api_get` — `GET` calls, always allowed.
  - `proxmox_api_call` — mutating calls. Registered **only** with `--allow-write`; the service enforces the gate
    as well. Search hides non-GET routes when write mode is off.
- Long-running operations return a UPID unchanged; polling is just `proxmox_api_get` on the task status route.
- **Large responses** are handled generically, statelessly, and never touch the disk:
  1. `proxmox_api_get` / `proxmox_api_call` accept a `filter` argument: an expression in a jq-style DSL
     applied server-side to the decoded `data` before anything is returned to the agent
     (e.g. `.[] | select(.status=="running") | {vmid, name}`).
  2. A hard output cap (default about 20-30 KB). When exceeded, the result is cut and the response carries
     metadata: total item count, `truncated: true`, and a hint to re-call with `filter` or a narrower query.
     Native Proxmox paging/limit parameters (`limit`, `start`, ...) are passed through like any other parameter.
  3. No server-side result store: the agent simply repeats the (idempotent) call with a better filter.
  - The filter engine is a sandboxed library: execution timeout, output cap, and **no file or environment
    access** (functions such as `load`/`env`/`input` are disabled). Engine: `gojq`.
- No curated typed layer is planned. It is reconsidered only if real usage shows a specific flow that the
  generic tools cannot serve well, and then it stays a few tools, not a catalog mirror.

## 6. Repository layout

Standard Go project layout, strict layering. Module path is `proxmox-mcp` for now (renamed when the GitHub repo exists). License: MIT.

```
cmd/
  proxmox-mcp/main.go         # wiring only: config -> repo -> service -> controller -> run
internal/
  models/                     # all domain models
  repo/                       # CONTRACTS ONLY (interfaces)
    proxmox.go                # interface API { Do(ctx, product, method, path, params) ... }
    httpapi/                  # implementation on top of pkg/proxmox
      repo.go                 # constructor + struct repo
      do.go                   # request execution, envelope decoding, error mapping
  service/                    # business logic, split by entity
    catalog/                  # route validation, read/write classification, search
    api/                      # generic get/call orchestration, write gate
    filter/                   # sandboxed jq-style filtering and output capping
    product/                  # product descriptors: pve, pbs
  controller/                 # input adapters
    stdio/mcp/server/ctl.go   # registers tool handlers on the MCP server
    # http/mcp/... intentionally absent for now; same shape would be added later
  middleware/                 # credential provider, product-enabled check, write gate, redaction, standard errors
  config/                     # non-secret configuration
  catalogdata/                # generated, embedded route catalogs (pve.json, pbs.json)
pkg/                          # reusable by the community; no dependency on internal/ or MCP
  proxmox/                    # generic Proxmox API client: auth schemes, envelope, tasks (UPID)
  proxmox/apidoc/             # parser for apidoc.js -> route model
tools/
  genapidoc/                  # go:generate tool that builds catalogdata from apidoc.js
.github/workflows/
```

### Layer rules

- Dependencies point inward only: `controller → service → repo (interface)`; `repo/<impl> → pkg`.
- `internal/repo/<name>.go` holds **only** the interface. Implementations live in `internal/repo/<impl>/`:
  `repo.go` has the constructor and the `repo` struct; methods go into separate files by concern.
- `service` depends on `repo` interfaces only, never on an implementation or a controller.
- `controller` is a pure input adapter: decode input, call a service, encode output. No business logic.
- `internal/models` is the single home of domain types.
- `pkg/` stays free of MCP and `internal/`. The generic client and the `apidoc.js` parser are intended to be
  useful to the community on their own.

## 7. MCP implementation

Use the official Go SDK (`github.com/modelcontextprotocol/go-sdk`) unless it proves blocking. It is wrapped only
inside `internal/controller`, so replacing it touches no other layer. `OPEN`: confirm SDK maturity at
implementation time.

## 8. Configuration

Flags first, then env, optional file. Precedence: flag > env > file > default.
Non-secret settings only, for example `PVE_URL`, `PBS_URL`, `--areas`, `--allow-write`, `--ca-file`.
Per-product `<PREFIX>_TLS_SERVER_NAME` overrides the hostname used for TLS verification (pinned self-signed certificates issued for another name). Secrets are read **only** from the `*_API_TOKEN` variables of the process environment (see section 3).

## 9. Build and release

- GitHub Actions: `ci.yml` (vet, lint, test with `-race`, build) on every PR; `release.yml` on tag `v*`
  using GoReleaser.
- Artifact: `proxmox-mcp` for linux/darwin/windows × amd64/arm64, checksums, SBOM. Signing (cosign keyless) `OPEN`.
- Static builds (`CGO_ENABLED=0`), version injected via `-ldflags`.
- Optional container image to GHCR (distroless, non-root), after the first stable release.

## 10. Testing

- Unit tests per layer against interfaces (fake repos for services, `httptest` servers for the client).
- Catalog tests: generator output is deterministic; classification of read/write routes is correct.
- Security tests: no token in logs/errors, token-needed path, write gate, product-disabled path, upstream pinning.
- Integration tests against a real Proxmox instance are opt-in (build tag), never part of default CI.

## 11. Milestones

1. **Done:** skeleton, config, stdio controller, PVE, `proxmox_api_get`, jq `filter` + output cap (gojq sandbox verified by tests).
2. **Done (PVE):** `apidoc.js` parser (`pkg/proxmox/apidoc`), generator (`tools/genapidoc`, `make catalog`), embedded catalog, areas (`--areas`), `proxmox_api_search`, route validation, `proxmox_api_call` behind `--allow-write`.
3. **Done (PBS):** descriptor, catalog (349 routes, `_upgrade_` protocol routes excluded), verified read-only against a real PBS 4.2.
4. First tag: `v0.0.1-alpha` (published as a GitHub pre-release; a stable release is announced only after real-world use). HTTP transport only after real-world use, if there is demand.

## 12. Open questions summary

1. Final module path / GitHub org.
2. ~~Filter engine~~ **Decided: `gojq`** (library by design, small dependency tree, jq syntax that LLMs know well).
   `yq` was rejected: heavy dependencies, file/env operators to disable, syntax only close to jq.
   Remaining: verify how to disable `env`/`input`/`$ENV` in gojq (custom environ loader, no input iterator)
   and enforce the timeout via `context`.
3. Granularity of write permissions.
4. Multiple instances of one product (named targets).
5. TLS fingerprint pinning for self-signed upstreams.
6. Release signing.
