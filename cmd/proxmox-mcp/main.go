// Command proxmox-mcp is an MCP server for the Proxmox product family (stdio).
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/kaiyga/proxmox-mcp/internal/catalogdata"
	"github.com/kaiyga/proxmox-mcp/internal/config"
	"github.com/kaiyga/proxmox-mcp/internal/controller/stdio/mcp/server"
	"github.com/kaiyga/proxmox-mcp/internal/repo/httpapi"
	"github.com/kaiyga/proxmox-mcp/internal/service/api"
	"github.com/kaiyga/proxmox-mcp/internal/service/catalog"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "proxmox-mcp:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(os.Args[1:], os.Getenv, func(m string) { fmt.Fprintln(os.Stderr, m) })
	if err != nil {
		return err
	}
	clients := make(map[string]*http.Client, len(cfg.Products))
	for _, p := range cfg.Products {
		if clients[p.Name], err = cfg.HTTPClient(p.Name); err != nil {
			return err
		}
	}
	data, err := catalogdata.Load(cfg.Products)
	if err != nil {
		return err
	}
	cat, err := catalog.New(data, cfg.Areas)
	if err != nil {
		return err
	}
	svc := api.New(httpapi.New(cfg.Products, cfg.URLs, clients), cfg, cfg.Products, cat, cfg.AllowWrite)
	return server.New(svc, version).Run(ctx)
}
