package server

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaiyga/proxmox-mcp/internal/models"
)

type getInput struct {
	Product string            `json:"product" jsonschema:"Product to query, one of the enabled products"`
	Path    string            `json:"path" jsonschema:"API path without the /api2/json prefix, e.g. /nodes or /cluster/resources"`
	Params  map[string]string `json:"params,omitempty" jsonschema:"Query parameters"`
	Filter  string            `json:"filter,omitempty" jsonschema:"Optional jq expression applied to the response data to select fields and shrink the output"`
}

func (s *Server) registerGet() {
	mcp.AddTool(s.mcp, &mcp.Tool{
		Name: "proxmox_api_get",
		Description: "Read-only GET call to a Proxmox API. Enabled products: " + strings.Join(s.api.Products(), ", ") +
			". Find routes with proxmox_api_search first. Large responses are truncated; use `filter` (jq) to select only what is needed.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getInput) (*mcp.CallToolResult, any, error) {
		res, err := s.api.Get(ctx, models.Request{Product: in.Product, Path: in.Path, Params: in.Params, Filter: in.Filter})
		if err != nil {
			return errResult(err), nil, nil
		}
		return textResult(formatResult(res), false), nil, nil
	})
}
