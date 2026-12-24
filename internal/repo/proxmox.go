// Package repo declares the contracts of the data-access layer.
package repo

import (
	"context"
	"encoding/json"
	"net/url"
)

// API executes a call against a Proxmox product and returns the response data.
type API interface {
	Do(ctx context.Context, product, token, method, path string, params url.Values) (json.RawMessage, error)
}
