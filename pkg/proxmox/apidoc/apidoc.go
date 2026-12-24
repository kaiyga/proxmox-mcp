// Package apidoc parses the apidoc.js schema that every Proxmox product
// publishes (e.g. /pve-docs/api-viewer/apidoc.js) into a flat list of routes.
package apidoc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"
)

const maxParamDesc = 200

// Param is one request parameter of a route (path parameters included).
type Param struct {
	Name     string   `json:"name"`
	Type     string   `json:"type,omitempty"`
	Required bool     `json:"required,omitempty"`
	Desc     string   `json:"desc,omitempty"`
	Enum     []string `json:"enum,omitempty"`
}

// Route is one API operation: an HTTP method on a path template such as
// /nodes/{node}/qemu/{vmid}.
type Route struct {
	Method string  `json:"method"`
	Path   string  `json:"path"`
	Desc   string  `json:"desc"`
	Params []Param `json:"params,omitempty"`
}

type node struct {
	Path     string                `json:"path"`
	Info     map[string]methodInfo `json:"info"`
	Children []node                `json:"children"`
}

type methodInfo struct {
	Description string `json:"description"`
	Parameters  struct {
		Properties map[string]struct {
			Type        any    `json:"type"`
			Description string `json:"description"`
			Optional    any    `json:"optional"`
			Enum        []any  `json:"enum"`
		} `json:"properties"`
	} `json:"parameters"`
}

// Parse reads an apidoc.js file ("const apiSchema = [ ... ];" followed by UI code).
// The result is sorted by path, then method, so output is deterministic.
func Parse(r io.Reader) ([]Route, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	i := bytes.Index(b, []byte("apiSchema"))
	if i < 0 {
		return nil, errors.New("apidoc: apiSchema not found")
	}
	j := bytes.IndexByte(b[i:], '[')
	if j < 0 {
		return nil, errors.New("apidoc: schema array not found")
	}
	var tree []node
	if err := json.NewDecoder(bytes.NewReader(b[i+j:])).Decode(&tree); err != nil {
		return nil, fmt.Errorf("apidoc: decode schema: %w", err)
	}

	var routes []Route
	var walk func(n node)
	walk = func(n node) {
		for method, info := range n.Info {
			if strings.Contains(n.Path, "/_upgrade_") {
				continue // HTTP/2 backup/restore protocol upgrade, not a REST call
			}
			routes = append(routes, toRoute(method, n.Path, info))
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, n := range tree {
		walk(n)
	}
	sort.Slice(routes, func(a, b int) bool {
		if routes[a].Path != routes[b].Path {
			return routes[a].Path < routes[b].Path
		}
		return routes[a].Method < routes[b].Method
	})
	return routes, nil
}

func toRoute(method, path string, info methodInfo) Route {
	rt := Route{Method: method, Path: path, Desc: info.Description}
	for name, p := range info.Parameters.Properties {
		param := Param{Name: name, Desc: truncate(p.Description, maxParamDesc), Required: p.Optional != float64(1)}
		param.Type, _ = p.Type.(string)
		for _, e := range p.Enum {
			param.Enum = append(param.Enum, fmt.Sprint(e))
		}
		rt.Params = append(rt.Params, param)
	}
	sort.Slice(rt.Params, func(a, b int) bool { return rt.Params[a].Name < rt.Params[b].Name })
	return rt
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}
