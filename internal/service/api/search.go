package api

import (
	"github.com/kaiyga/proxmox-mcp/internal/models"
	"github.com/kaiyga/proxmox-mcp/internal/service/catalog"
	"github.com/kaiyga/proxmox-mcp/pkg/proxmox/apidoc"
)

// SearchLimit is the maximum number of routes returned by one search.
const SearchLimit = 15

// Areas lists the enabled areas of a product.
func (s *Service) Areas(product string) ([]catalog.AreaInfo, error) {
	if !s.enabled(product) {
		return nil, models.ErrUnknownProduct(product)
	}
	return s.catalog.Areas(product), nil
}

// Search finds routes by area and/or keywords. Write routes are listed only in write mode.
func (s *Service) Search(product, area, query string) ([]apidoc.Route, int, error) {
	if !s.enabled(product) {
		return nil, 0, models.ErrUnknownProduct(product)
	}
	routes, total := s.catalog.Search(product, area, query, s.allowWrite, SearchLimit)
	return routes, total, nil
}
