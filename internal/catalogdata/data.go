// Package catalogdata embeds the generated route catalogs (see tools/genapidoc).
package catalogdata

import (
	"embed"
	"encoding/json"
	"fmt"

	"github.com/kaiyga/proxmox-mcp/internal/models"
	"github.com/kaiyga/proxmox-mcp/pkg/proxmox/apidoc"
)

//go:embed *.json
var files embed.FS

// Load returns the routes of the given products keyed by product name.
func Load(products []models.Product) (map[string][]apidoc.Route, error) {
	out := make(map[string][]apidoc.Route, len(products))
	for _, p := range products {
		b, err := files.ReadFile(p.Name + ".json")
		if err != nil {
			return nil, fmt.Errorf("catalog for %s: %w", p.Name, err)
		}
		var routes []apidoc.Route
		if err := json.Unmarshal(b, &routes); err != nil {
			return nil, fmt.Errorf("catalog for %s: %w", p.Name, err)
		}
		out[p.Name] = routes
	}
	return out, nil
}
