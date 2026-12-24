// Package httpapi implements repo.API over HTTPS using pkg/proxmox.
package httpapi

import (
	"net/http"

	"github.com/kaiyga/proxmox-mcp/internal/models"
	"github.com/kaiyga/proxmox-mcp/internal/repo"
	"github.com/kaiyga/proxmox-mcp/pkg/proxmox"
)

type repoImpl struct {
	clients map[string]*proxmox.Client
}

// New builds a repo with one client per product. urls and hcs map product name to base URL and HTTP client.
func New(products []models.Product, urls map[string]string, hcs map[string]*http.Client) repo.API {
	r := &repoImpl{clients: make(map[string]*proxmox.Client, len(products))}
	for _, p := range products {
		if u, ok := urls[p.Name]; ok {
			r.clients[p.Name] = proxmox.New(u, p.AuthPrefix, hcs[p.Name])
		}
	}
	return r
}
