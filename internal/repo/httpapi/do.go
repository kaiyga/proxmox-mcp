package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/kaiyga/proxmox-mcp/internal/models"
	"github.com/kaiyga/proxmox-mcp/pkg/proxmox"
)

func (r *repoImpl) Do(ctx context.Context, product, token, method, path string, params url.Values) (json.RawMessage, error) {
	c, ok := r.clients[product]
	if !ok {
		return nil, models.ErrUnknownProduct(product)
	}
	data, err := c.Do(ctx, token, method, path, params)
	var apiErr *proxmox.APIError
	if errors.As(err, &apiErr) && (apiErr.Status == http.StatusUnauthorized || apiErr.Status == http.StatusForbidden) {
		return nil, models.ErrUpstreamDenied(product)
	}
	return data, err
}
