// Package proxmox is a minimal client for the REST API shared by the Proxmox
// products (VE, Backup Server, Mail Gateway).
package proxmox

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	apiPrefix = "/api2/json"
	maxBody   = 32 << 20 // upper bound for a single upstream response
)

// Client talks to one Proxmox instance. It holds no credentials: the token is
// supplied with every call.
type Client struct {
	base       string
	authPrefix string
	hc         *http.Client
}

// New returns a client for baseURL. authPrefix is prepended to the token in the
// Authorization header, e.g. "PVEAPIToken=".
func New(baseURL, authPrefix string, hc *http.Client) *Client {
	return &Client{base: strings.TrimRight(baseURL, "/"), authPrefix: authPrefix, hc: hc}
}

// APIError is returned for any non-2xx upstream answer.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("proxmox: http %d: %s", e.Status, e.Message) }

// Do performs a call and returns the content of the {"data": ...} envelope.
// For GET and DELETE the params go into the query string, otherwise into a form body.
func (c *Client) Do(ctx context.Context, token, method, path string, params url.Values) (json.RawMessage, error) {
	target := c.base + apiPrefix + path
	var body io.Reader
	switch {
	case len(params) == 0:
	case method == http.MethodGet || method == http.MethodDelete:
		target += "?" + params.Encode()
	default:
		body = strings.NewReader(params.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", c.authPrefix+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if len(raw) > maxBody {
		return nil, fmt.Errorf("response exceeds %d bytes", maxBody)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return nil, &APIError{Status: resp.StatusCode, Message: msg}
	}

	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("decode envelope: %w", err)
	}
	return env.Data, nil
}
