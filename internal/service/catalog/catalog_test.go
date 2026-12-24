package catalog

import (
	"testing"

	"github.com/kaiyga/proxmox-mcp/pkg/proxmox/apidoc"
)

var routes = map[string][]apidoc.Route{"pve": {
	{Method: "GET", Path: "/", Desc: "Root index."},
	{Method: "GET", Path: "/nodes", Desc: "Cluster node index."},
	{Method: "GET", Path: "/nodes/{node}/qemu", Desc: "Virtual machine index."},
	{Method: "POST", Path: "/nodes/{node}/qemu/{vmid}/status/start", Desc: "Start virtual machine."},
	{Method: "GET", Path: "/nodes/{node}/storage", Desc: "Storage index."},
	{Method: "GET", Path: "/nodes/{node}/storage/{storage}/status", Desc: "Storage status."},
	{Method: "GET", Path: "/cluster/ha/status/current", Desc: "HA status."},
	{Method: "GET", Path: "/nodes/{node}/x/{id}", Desc: "templated"},
	{Method: "GET", Path: "/nodes/{node}/x/special", Desc: "literal wins"},
}}

func TestMatch(t *testing.T) {
	c, _ := New(routes, nil)
	cases := []struct {
		method, path, desc string
		ok                 bool
	}{
		{"GET", "/nodes", "Cluster node index.", true},
		{"GET", "/nodes/n1/qemu", "Virtual machine index.", true},
		{"POST", "/nodes/n1/qemu/100/status/start", "Start virtual machine.", true},
		{"GET", "/nodes/n1/qemu/100/status/start", "", false},
		{"GET", "/nodes/n1/x/special", "literal wins", true},
		{"GET", "/nodes/n1/x/other", "templated", true},
		{"GET", "/nodes//qemu", "", false},
		{"GET", "/nodes/n1", "", false},
	}
	for _, tc := range cases {
		r, ok := c.Match("pve", tc.method, tc.path)
		if ok != tc.ok || r.Desc != tc.desc {
			t.Errorf("%s %s: got %q, %v", tc.method, tc.path, r.Desc, ok)
		}
	}
}

func TestAreas(t *testing.T) {
	c, _ := New(routes, nil)
	var names []string
	for _, a := range c.Areas("pve") {
		names = append(names, a.Name)
	}
	want := []string{"pve", "pve/cluster/ha", "pve/nodes", "pve/nodes/qemu", "pve/nodes/storage", "pve/nodes/x"}
	if len(names) != len(want) {
		t.Fatalf("got %v", names)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("got %v, want %v", names, want)
		}
	}
}

func TestAreaRestriction(t *testing.T) {
	c, err := New(routes, []string{"pve/nodes/storage"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Match("pve", "GET", "/nodes/n1/storage"); !ok {
		t.Error("enabled area must match")
	}
	if _, ok := c.Match("pve", "GET", "/nodes/n1/qemu"); ok {
		t.Error("disabled area must not match")
	}
	if _, err := New(routes, []string{"pve/nope"}); err == nil {
		t.Error("unknown area must fail")
	}
	// a parent spec enables the whole subtree
	c, _ = New(routes, []string{"pve/nodes"})
	if _, ok := c.Match("pve", "POST", "/nodes/n1/qemu/1/status/start"); !ok {
		t.Error("subtree must be enabled")
	}
}

func TestSearch(t *testing.T) {
	c, _ := New(routes, nil)
	got, total := c.Search("pve", "", "virtual machine", false, 10)
	if total != 1 || got[0].Method != "GET" {
		t.Errorf("read-only search must hide POST: %v %d", got, total)
	}
	if _, total := c.Search("pve", "", "virtual machine", true, 10); total != 2 {
		t.Errorf("write search total = %d", total)
	}
	if got, total := c.Search("pve", "pve/nodes/storage", "", false, 1); total != 2 || len(got) != 1 {
		t.Errorf("area search: %v %d", got, total)
	}
}
