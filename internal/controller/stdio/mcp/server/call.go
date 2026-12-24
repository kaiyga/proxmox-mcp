package server

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaiyga/proxmox-mcp/internal/models"
)

type callInput struct {
	Product string            `json:"product" jsonschema:"Product to modify, one of the enabled products"`
	Method  string            `json:"method" jsonschema:"HTTP method: POST, PUT or DELETE"`
	Path    string            `json:"path" jsonschema:"API path without the /api2/json prefix"`
	Params  map[string]string `json:"params,omitempty" jsonschema:"Request parameters (sent as a form body, or as query for DELETE)"`
	Filter  string            `json:"filter,omitempty" jsonschema:"Optional jq expression applied to the response data"`
}

// registerCall adds the mutating tool; it exists only when the operator enabled write mode.
func (s *Server) registerCall() {
	mcp.AddTool(s.mcp, &mcp.Tool{
		Name: "proxmox_api_call",
		Description: "MUTATING call (POST, PUT, DELETE) to a Proxmox API: can start, stop, change or destroy resources. " +
			"Enabled products: " + strings.Join(s.api.Products(), ", ") +
			". Confirm intent with the user before destructive operations. Long operations return a task id (UPID).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in callInput) (*mcp.CallToolResult, any, error) {
		res, err := s.api.Call(ctx, models.Request{Product: in.Product, Method: strings.ToUpper(in.Method), Path: in.Path, Params: in.Params, Filter: in.Filter})
		if err != nil {
			return errResult(err), nil, nil
		}
		return textResult(formatResult(res), false), nil, nil
	})
}
