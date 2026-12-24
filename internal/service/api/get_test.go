package api

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"

	"github.com/kaiyga/proxmox-mcp/internal/models"
	"github.com/kaiyga/proxmox-mcp/internal/service/catalog"
	"github.com/kaiyga/proxmox-mcp/pkg/proxmox/apidoc"
)

func testCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(map[string][]apidoc.Route{"pve": {
		{Method: "GET", Path: "/nodes", Desc: "list nodes"},
		{Method: "GET", Path: "/nodes/{node}/status", Desc: "node status"},
		{Method: "POST", Path: "/nodes/{node}/qemu/{vmid}/status/start", Desc: "start vm"},
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

type fakeRepo struct {
	token, path string
	params      url.Values
	calls       int
}

func (f *fakeRepo) Do(_ context.Context, _, token, _, path string, params url.Values) (json.RawMessage, error) {
	f.calls++
	f.token, f.path, f.params = token, path, params
	return json.RawMessage(`[1,2,3]`), nil
}

type creds map[string]string

func (c creds) Token(_ context.Context, p string) (string, bool) { t, ok := c[p]; return t, ok }

func TestGet(t *testing.T) {
	f := &fakeRepo{}
	s := New(f, creds{"pve": "tok"}, []models.Product{models.PVE}, testCatalog(t), false)
	res, err := s.Get(context.Background(), models.Request{Product: "pve", Path: "/nodes", Params: map[string]string{"a": "b"}, Filter: "length"})
	if err != nil || res.Output != "3" || f.token != "tok" || f.params.Get("a") != "b" {
		t.Fatalf("got %+v, %v, %+v", res, err, f)
	}
}

func TestGetRejects(t *testing.T) {
	f := &fakeRepo{}
	s := New(f, creds{}, []models.Product{models.PVE}, testCatalog(t), false)
	cases := []struct {
		name string
		req  models.Request
		want string
	}{
		{"no token", models.Request{Product: "pve", Path: "/nodes"}, "mcp: pve: token needed"},
		{"unknown product", models.Request{Product: "pbs", Path: "/nodes"}, `mcp: unknown product "pbs"`},
		{"traversal", models.Request{Product: "pve", Path: "/nodes/../access"}, models.ErrBadPath.Error()},
		{"query in path", models.Request{Product: "pve", Path: "/nodes?x=1"}, models.ErrBadPath.Error()},
		{"relative", models.Request{Product: "pve", Path: "nodes"}, models.ErrBadPath.Error()},
		{"not in catalog", models.Request{Product: "pve", Path: "/access/users"}, models.ErrUnknownRoute.Error()},
		{"GET on write-only route", models.Request{Product: "pve", Path: "/nodes/n1/qemu/100/status/start"}, models.ErrUnknownRoute.Error()},
	}
	for _, c := range cases {
		_, err := s.Get(context.Background(), c.req)
		if err == nil || err.Error() != c.want {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
	if f.calls != 0 {
		t.Errorf("repo must not be called, got %d calls", f.calls)
	}
}

func TestCallWriteGate(t *testing.T) {
	req := models.Request{Product: "pve", Method: "POST", Path: "/nodes/n1/qemu/100/status/start"}
	f := &fakeRepo{}

	off := New(f, creds{"pve": "tok"}, []models.Product{models.PVE}, testCatalog(t), false)
	if _, err := off.Call(context.Background(), req); err != models.ErrWriteDisabled || f.calls != 0 {
		t.Fatalf("want write disabled, got %v (calls %d)", err, f.calls)
	}

	on := New(f, creds{"pve": "tok"}, []models.Product{models.PVE}, testCatalog(t), true)
	if _, err := on.Call(context.Background(), req); err != nil || f.calls != 1 {
		t.Fatalf("got %v (calls %d)", err, f.calls)
	}
	req.Method = "GET"
	if _, err := on.Call(context.Background(), req); err == nil {
		t.Fatal("Call must reject GET")
	}
}
