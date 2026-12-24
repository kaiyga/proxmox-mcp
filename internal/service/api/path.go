package api

import (
	"strings"

	"github.com/kaiyga/proxmox-mcp/internal/models"
)

// validatePath accepts only plain absolute API paths such as "/nodes/pve1/status".
// Query strings belong in params; traversal and odd characters are rejected.
func validatePath(p string) error {
	if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, "?#\\%") {
		return models.ErrBadPath
	}
	for _, seg := range strings.Split(p[1:], "/") {
		if seg == ".." || seg == "." {
			return models.ErrBadPath
		}
	}
	return nil
}
