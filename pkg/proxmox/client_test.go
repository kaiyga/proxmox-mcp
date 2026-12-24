package proxmox

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestDo(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api2/json/nodes" || r.URL.Query().Get("x") != "1" || r.Header.Get("Authorization") != "PVEAPIToken=u@r!i=s" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"node":"n1"}]}`))
	}))
	defer srv.Close()

	c := New(srv.URL+"/", "PVEAPIToken=", srv.Client())
	data, err := c.Do(context.Background(), "u@r!i=s", http.MethodGet, "/nodes", url.Values{"x": {"1"}})
	if err != nil || string(data) != `[{"node":"n1"}]` {
		t.Fatalf("got %s, %v", data, err)
	}
}

func TestDoAPIError(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no", http.StatusUnauthorized)
	}))
	defer srv.Close()

	_, err := New(srv.URL, "PVEAPIToken=", srv.Client()).Do(context.Background(), "SECRET", http.MethodGet, "/x", nil)
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.Status != 401 || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("got %v", err)
	}
}
