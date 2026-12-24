package api

import (
	"context"
	"net/http"
	"net/url"

	"github.com/kaiyga/proxmox-mcp/internal/models"
	"github.com/kaiyga/proxmox-mcp/internal/service/filter"
)

// Get performs a read-only call.
func (s *Service) Get(ctx context.Context, req models.Request) (models.Result, error) {
	req.Method = http.MethodGet
	return s.do(ctx, req)
}

// Call performs a mutating call (POST, PUT or DELETE). It requires write mode.
func (s *Service) Call(ctx context.Context, req models.Request) (models.Result, error) {
	if !s.allowWrite {
		return models.Result{}, models.ErrWriteDisabled
	}
	switch req.Method {
	case http.MethodPost, http.MethodPut, http.MethodDelete:
		return s.do(ctx, req)
	}
	return models.Result{}, models.ErrUnknownRoute
}

func (s *Service) do(ctx context.Context, req models.Request) (models.Result, error) {
	if !s.enabled(req.Product) {
		return models.Result{}, models.ErrUnknownProduct(req.Product)
	}
	if err := validatePath(req.Path); err != nil {
		return models.Result{}, err
	}
	if _, ok := s.catalog.Match(req.Product, req.Method, req.Path); !ok {
		return models.Result{}, models.ErrUnknownRoute
	}
	token, ok := s.creds.Token(ctx, req.Product)
	if !ok {
		return models.Result{}, models.ErrTokenNeeded(req.Product)
	}

	params := make(url.Values, len(req.Params))
	for k, v := range req.Params {
		params.Set(k, v)
	}
	data, err := s.repo.Do(ctx, req.Product, token, req.Method, req.Path, params)
	if err != nil {
		return models.Result{}, err
	}
	return filter.Apply(ctx, data, req.Filter, MaxOutput)
}
