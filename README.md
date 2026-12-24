# proxmox-mcp

An [MCP](https://modelcontextprotocol.io) server that lets an AI agent work with the
**Proxmox VE** and **Proxmox Backup Server** APIs. One binary, stdio transport.

> **Status: alpha (`v0.0.1-alpha`).** Under test; interfaces may change.

## How it works

The Proxmox APIs have about a thousand endpoints. Instead of one tool per endpoint (which would flood the
agent's context), the server exposes a **tiny fixed set of tools** and a **built-in route catalog** generated
from Proxmox's own API schema:

| Tool | Purpose |
|---|---|
| `proxmox_api_search` | Discover routes: lists areas, or finds routes by area and keywords (with parameters when few match) |
| `proxmox_api_get` | Read-only `GET` call |
| `proxmox_api_call` | `POST`/`PUT`/`DELETE`. **Exists only with `--allow-write`** |

## Features

- **Pass-through, no per-endpoint code:** new Proxmox versions work as soon as the catalog is regenerated.
- **Areas:** routes are grouped by product and section (`pve/nodes/qemu`, `pbs/admin/datastore`, ...).
  Restrict the server with `--areas pve/nodes,pbs/admin/datastore`; everything else is unreachable.
- **`filter` argument:** a [jq](https://jqlang.org) expression applied server-side to the response, e.g.
  `.[] | select(.status=="running") | {vmid, name}`. Large answers are capped (~24 KB) and tell the agent how to narrow them.
  The filter is sandboxed: no environment, file or input access.
- **Read-only by default.**
- **Your credentials stay yours:** the server has no token setting of its own. Tokens come from the environment of
  the process your agent starts, and a product without a token is simply disabled.
- **Route validation:** method and path must exist in the catalog, so the agent cannot call arbitrary URLs.

## Install

Download a binary for your platform from the Releases page, or build from source (Go required):

```
go install github.com/kaiyga/proxmox-mcp/cmd/proxmox-mcp@latest
# or, from a clone:
make build        # produces ./bin/proxmox-mcp
```

## Configure

Create an API token in Proxmox, preferably with privilege separation and a read-only role
(e.g. `PVEAuditor` on PVE, `Audit` on PBS). Then give the server its settings through the environment:

| Variable | Meaning |
|---|---|
| `PVE_URL`, `PVE_API_TOKEN` | Proxmox VE base URL (`https://host:8006`) and token `user@realm!name=secret` |
| `PBS_URL`, `PBS_API_TOKEN` | Backup Server base URL (`https://host:8007`) and token `user@realm!name:secret` (**colon**) |
| `<PRODUCT>_TLS_SERVER_NAME` | Optional: hostname to verify the certificate against |

A product is enabled only when both its URL and token are set. URLs must be `https`.

Flags: `--areas`, `--allow-write`, `--ca-file <pem>` (trust a custom or pinned CA),
`--insecure-skip-verify` (unsafe, warns loudly).

### Claude Code

```
claude mcp add proxmox -- /path/to/proxmox-mcp --ca-file /path/to/ca.pem
```

Keep secrets out of files by letting the agent expand them from its own environment, e.g. in `.mcp.json`:

```json
{
  "mcpServers": {
    "proxmox": {
      "command": "/path/to/proxmox-mcp",
      "args": ["--ca-file", "/path/to/ca.pem"],
      "env": {
        "PVE_URL": "https://pve.example.com:8006",
        "PVE_API_TOKEN": "${PVE_API_TOKEN}",
        "PBS_URL": "https://pbs.example.com:8007",
        "PBS_API_TOKEN": "${PBS_API_TOKEN}"
      }
    }
  }
}
```

Other MCP clients use the same shape: a command, its arguments, and an `env` block.

## Security notes

- Prefer a dedicated, least-privilege token. Add `--allow-write` only when you really need changes.
- Self-signed Proxmox certificates: pin the certificate with `--ca-file` instead of using `--insecure-skip-verify`.
- Redirects are never followed, so the token cannot be sent to another host.
- Details: [DESIGN.md](DESIGN.md). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md).

## Limits

- stdio only (no HTTP transport yet).
- Proxmox Mail Gateway is not supported (it has no API tokens).
- API paths containing `%` (for example encoded volume ids) are rejected for now.

## License

MIT
