// Package catalog answers "does this route exist, which area is it in, and what
// matches this query" over the generated route catalogs.
package catalog

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kaiyga/proxmox-mcp/pkg/proxmox/apidoc"
)

type entry struct {
	apidoc.Route
	segs     []string
	area     string
	literals int
}

// Catalog holds the routes of the enabled areas only: routes outside them are
// neither reachable nor searchable.
type Catalog struct {
	routes map[string][]entry
}

// AreaInfo describes one area for discovery.
type AreaInfo struct {
	Name   string // e.g. "pve/nodes/qemu"
	Routes int
}

// New builds a catalog. specs restricts it to areas (empty means all); a spec
// such as "pve/nodes" enables that area and everything below it.
func New(data map[string][]apidoc.Route, specs []string) (*Catalog, error) {
	c := &Catalog{routes: map[string][]entry{}}
	used := make(map[string]bool, len(specs))
	for product, routes := range data {
		for _, r := range routes {
			e := newEntry(product, r)
			if len(specs) > 0 && !matchAny(specs, e.area, used) {
				continue
			}
			c.routes[product] = append(c.routes[product], e)
		}
	}
	for _, s := range specs {
		if !used[s] {
			return nil, fmt.Errorf("unknown area %q", s)
		}
	}
	return c, nil
}

func matchAny(specs []string, area string, used map[string]bool) bool {
	ok := false
	for _, s := range specs {
		if area == s || strings.HasPrefix(area, s+"/") {
			used[s], ok = true, true
		}
	}
	return ok
}

func newEntry(product string, r apidoc.Route) entry {
	e := entry{Route: r, segs: split(r.Path)}
	var lit []string
	for _, s := range e.segs {
		if s != "" && !isPlaceholder(s) {
			e.literals++
			if len(lit) < 2 {
				lit = append(lit, s)
			}
		}
	}
	e.area = strings.Join(append([]string{product}, lit...), "/")
	return e
}

func split(p string) []string { return strings.Split(strings.Trim(p, "/"), "/") }

func isPlaceholder(s string) bool { return strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") }

// Match finds the route for a concrete path. When several templates fit, the
// one with the most literal segments wins, as in Proxmox's own router.
func (c *Catalog) Match(product, method, path string) (apidoc.Route, bool) {
	segs := split(path)
	var best *entry
	for i := range c.routes[product] {
		e := &c.routes[product][i]
		if e.Method != method || len(e.segs) != len(segs) || !fits(e.segs, segs) {
			continue
		}
		if best == nil || e.literals > best.literals {
			best = e
		}
	}
	if best == nil {
		return apidoc.Route{}, false
	}
	return best.Route, true
}

func fits(tmpl, segs []string) bool {
	for i, t := range tmpl {
		if isPlaceholder(t) {
			if segs[i] == "" {
				return false
			}
		} else if t != segs[i] {
			return false
		}
	}
	return true
}

// Areas lists the enabled areas of a product.
func (c *Catalog) Areas(product string) []AreaInfo {
	counts := map[string]int{}
	for _, e := range c.routes[product] {
		counts[e.area]++
	}
	out := make([]AreaInfo, 0, len(counts))
	for n, k := range counts {
		out = append(out, AreaInfo{Name: n, Routes: k})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Search returns up to limit routes whose path or description contains every
// word of query, optionally inside an area (prefix match). Non-GET routes are
// included only when includeWrite is set. total is the number of matches.
func (c *Catalog) Search(product, area, query string, includeWrite bool, limit int) (routes []apidoc.Route, total int) {
	words := strings.Fields(strings.ToLower(query))
	for _, e := range c.routes[product] {
		if e.Method != "GET" && !includeWrite {
			continue
		}
		if area != "" && e.area != area && !strings.HasPrefix(e.area, area+"/") {
			continue
		}
		hay := strings.ToLower(e.Path + " " + e.Desc)
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		total++
		if len(routes) < limit {
			routes = append(routes, e.Route)
		}
	}
	return routes, total
}
