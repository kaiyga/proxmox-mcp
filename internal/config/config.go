// Package config loads non-secret settings and the per-product tokens from the
// environment of the agent-spawned process.
package config

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/kaiyga/proxmox-mcp/internal/models"
)

// Config is the runtime configuration. Tokens never leave this package except
// through Token.
type Config struct {
	Products []models.Product // enabled: both URL and token are present
	URLs     map[string]string
	CAFile   string
	Insecure bool
	// ServerNames overrides, per product, the hostname used for TLS verification and
	// SNI (<PREFIX>_TLS_SERVER_NAME), for pinned certificates issued for another name.
	ServerNames map[string]string
	// Areas restricts the reachable API surface, e.g. "pve/nodes,pve/storage" (empty: all).
	Areas      []string
	AllowWrite bool

	tokens map[string]string
}

// Load parses flags and reads <PREFIX>_URL / <PREFIX>_API_TOKEN through getenv.
// Warnings go to warn (stderr: stdout belongs to the MCP protocol).
func Load(args []string, getenv func(string) string, warn func(string)) (Config, error) {
	c := Config{URLs: map[string]string{}, ServerNames: map[string]string{}, tokens: map[string]string{}}
	fs := flag.NewFlagSet("proxmox-mcp", flag.ContinueOnError)
	fs.StringVar(&c.CAFile, "ca-file", "", "PEM file with the CA that signed the Proxmox certificate")
	areas := fs.String("areas", "", "comma-separated areas to enable, e.g. pve/nodes,pve/storage (default: all)")
	fs.BoolVar(&c.AllowWrite, "allow-write", false, "enable proxmox_api_call (POST/PUT/DELETE)")
	fs.BoolVar(&c.Insecure, "insecure-skip-verify", false, "do not verify the Proxmox TLS certificate (unsafe)")
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	if *areas != "" {
		c.Areas = strings.Split(*areas, ",")
	}
	if c.Insecure {
		warn("WARNING: TLS verification is disabled")
	}

	for _, p := range models.Products {
		rawURL, token := getenv(p.EnvPrefix+"_URL"), getenv(p.EnvPrefix+"_API_TOKEN")
		switch {
		case rawURL == "" && token == "":
			continue
		case rawURL == "" || token == "":
			warn(fmt.Sprintf("%s disabled: both %s_URL and %s_API_TOKEN are required", p.Name, p.EnvPrefix, p.EnvPrefix))
			continue
		}
		if u, err := url.Parse(rawURL); err != nil || u.Scheme != "https" || u.Host == "" {
			return c, fmt.Errorf("%s_URL must be an https URL", p.EnvPrefix)
		}
		if !strings.Contains(token, "!") || !strings.Contains(token, p.TokenSep) {
			warn(fmt.Sprintf("%s_API_TOKEN does not look like user@realm!name%ssecret; the upstream will probably reject it", p.EnvPrefix, p.TokenSep))
		}
		c.Products = append(c.Products, p)
		c.URLs[p.Name] = rawURL
		c.tokens[p.Name] = token
		if sn := getenv(p.EnvPrefix + "_TLS_SERVER_NAME"); sn != "" {
			c.ServerNames[p.Name] = sn
		}
	}
	if len(c.Products) == 0 {
		return c, errors.New("no product enabled: set <PRODUCT>_URL and <PRODUCT>_API_TOKEN (PRODUCT is PVE or PBS)")
	}
	return c, nil
}

// Token implements api.Credentials: tokens come from the process environment.
func (c Config) Token(_ context.Context, product string) (string, bool) {
	t, ok := c.tokens[product]
	return t, ok
}

// HTTPClient builds the upstream client of a product honoring CAFile, Insecure and its server name.
func (c Config) HTTPClient(product string) (*http.Client, error) {
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: c.Insecure, ServerName: c.ServerNames[product]}
	if c.CAFile != "" {
		pem, err := os.ReadFile(c.CAFile)
		if err != nil {
			return nil, fmt.Errorf("read ca file: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("ca file contains no certificates")
		}
		tlsCfg.RootCAs = pool
	}
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{TLSClientConfig: tlsCfg},
		// Never follow redirects: the Authorization header must not leave the pinned host.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}
