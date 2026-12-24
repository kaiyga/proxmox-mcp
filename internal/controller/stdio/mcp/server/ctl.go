// Package server is the stdio MCP input adapter.
package server

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaiyga/proxmox-mcp/internal/models"
	"github.com/kaiyga/proxmox-mcp/internal/service/api"
)

// Server wires MCP tools to services.
type Server struct {
	mcp *mcp.Server
	api *api.Service
}

// New registers the tools for the enabled products.
func New(svc *api.Service, version string) *Server {
	s := &Server{api: svc, mcp: mcp.NewServer(&mcp.Implementation{Name: "proxmox-mcp", Version: version}, nil)}
	s.registerSearch()
	s.registerGet()
	if svc.WriteEnabled() {
		s.registerCall()
	}
	return s
}

// Run serves MCP over stdin/stdout until ctx ends or the peer disconnects.
func (s *Server) Run(ctx context.Context) error {
	return s.mcp.Run(ctx, &mcp.StdioTransport{})
}

func textResult(text string, isErr bool) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: isErr, Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

func errResult(err error) *mcp.CallToolResult { return textResult("error: "+err.Error(), true) }

func formatResult(r models.Result) string {
	var b strings.Builder
	b.WriteString(r.Output)
	if r.Truncated {
		fmt.Fprintf(&b, "\n[truncated at %d bytes", api.MaxOutput)
		if r.InputItems >= 0 {
			fmt.Fprintf(&b, "; upstream returned %d items", r.InputItems)
		}
		b.WriteString("; call again with a narrower `filter` or `params`]")
	}
	return b.String()
}
