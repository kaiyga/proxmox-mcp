package server

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaiyga/proxmox-mcp/pkg/proxmox/apidoc"
)

// detailedUpTo: with this few matches the parameters of each route are listed.
const detailedUpTo = 3

type searchInput struct {
	Product string `json:"product" jsonschema:"Product to search, one of the enabled products"`
	Area    string `json:"area,omitempty" jsonschema:"Area to search in, e.g. pve/nodes/qemu. Omit both area and query to list the areas"`
	Query   string `json:"query,omitempty" jsonschema:"Words that must all appear in the route path or description"`
}

func (s *Server) registerSearch() {
	mcp.AddTool(s.mcp, &mcp.Tool{
		Name: "proxmox_api_search",
		Description: "Discover Proxmox API routes. With no area and no query it lists the areas; with an area and/or query it lists matching routes " +
			"(path, method, description; parameters when few match). Enabled products: " + strings.Join(s.api.Products(), ", ") + ".",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, any, error) {
		if in.Area == "" && in.Query == "" {
			areas, err := s.api.Areas(in.Product)
			if err != nil {
				return errResult(err), nil, nil
			}
			var b strings.Builder
			b.WriteString("Areas (pass one as `area` to narrow the search):\n")
			for _, a := range areas {
				fmt.Fprintf(&b, "%s (%d routes)\n", a.Name, a.Routes)
			}
			return textResult(b.String(), false), nil, nil
		}
		routes, total, err := s.api.Search(in.Product, in.Area, in.Query)
		if err != nil {
			return errResult(err), nil, nil
		}
		return textResult(formatRoutes(routes, total), false), nil, nil
	})
}

func formatRoutes(routes []apidoc.Route, total int) string {
	if total == 0 {
		return "no routes found; try fewer words or list the areas"
	}
	var b strings.Builder
	for _, r := range routes {
		fmt.Fprintf(&b, "%s %s - %s\n", r.Method, r.Path, r.Desc)
		if total <= detailedUpTo {
			for _, p := range r.Params {
				fmt.Fprintf(&b, "    %s\n", formatParam(p))
			}
		}
	}
	if total > len(routes) {
		fmt.Fprintf(&b, "[showing %d of %d; narrow with `area` or more words in `query`]\n", len(routes), total)
	}
	if total > detailedUpTo {
		fmt.Fprintf(&b, "[narrow to %d or fewer routes to see their parameters]\n", detailedUpTo)
	}
	return b.String()
}

func formatParam(p apidoc.Param) string {
	name := p.Name
	if p.Required {
		name += "*"
	}
	out := fmt.Sprintf("%s (%s)", name, p.Type)
	if len(p.Enum) > 0 {
		out += " [" + strings.Join(p.Enum, "|") + "]"
	}
	if p.Desc != "" {
		out += ": " + p.Desc
	}
	return out
}
