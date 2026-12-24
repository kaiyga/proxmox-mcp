// Package api implements the generic pass-through use cases.
package api

import (
	"context"

	"github.com/kaiyga/proxmox-mcp/internal/models"
	"github.com/kaiyga/proxmox-mcp/internal/repo"
	"github.com/kaiyga/proxmox-mcp/internal/service/catalog"
)

// MaxOutput caps the size of a result returned to the agent.
const MaxOutput = 24 << 10

// Credentials supplies the caller's token for a product.
type Credentials interface {
	Token(ctx context.Context, product string) (string, bool)
}

// Service validates requests against the catalog, calls the repo, and shapes the answer.
type Service struct {
	repo       repo.API
	creds      Credentials
	products   []models.Product
	catalog    *catalog.Catalog
	allowWrite bool
}

// New returns a service for the enabled products. Mutating calls need allowWrite.
func New(r repo.API, c Credentials, products []models.Product, cat *catalog.Catalog, allowWrite bool) *Service {
	return &Service{repo: r, creds: c, products: products, catalog: cat, allowWrite: allowWrite}
}

// Products lists the enabled product names.
func (s *Service) Products() []string {
	names := make([]string, len(s.products))
	for i, p := range s.products {
		names[i] = p.Name
	}
	return names
}

// WriteEnabled reports whether mutating calls are allowed.
func (s *Service) WriteEnabled() bool { return s.allowWrite }

func (s *Service) enabled(name string) bool {
	for _, p := range s.products {
		if p.Name == name {
			return true
		}
	}
	return false
}
