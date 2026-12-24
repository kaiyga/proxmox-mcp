package models

import (
	"errors"
	"fmt"
)

// ErrBadPath is returned for API paths that fail validation.
var ErrBadPath = errors.New("mcp: invalid api path")

// ErrTokenNeeded means no token is available for the product.
func ErrTokenNeeded(product string) error { return fmt.Errorf("mcp: %s: token needed", product) }

// ErrUpstreamDenied means the upstream rejected the token (401/403).
func ErrUpstreamDenied(product string) error { return fmt.Errorf("mcp: %s: upstream denied", product) }

// ErrUnknownProduct means the product is not enabled.
func ErrUnknownProduct(product string) error { return fmt.Errorf("mcp: unknown product %q", product) }

// ErrUnknownRoute means the method and path are not in the API catalog (or its area is disabled).
var ErrUnknownRoute = errors.New("mcp: unknown route (use proxmox_api_search to find routes)")

// ErrWriteDisabled means a mutating call was attempted without write mode.
var ErrWriteDisabled = errors.New("mcp: write disabled")
