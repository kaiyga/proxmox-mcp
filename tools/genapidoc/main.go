// Command genapidoc converts a product's apidoc.js into the embedded route catalog.
//
//	go run ./tools/genapidoc -product pve -in apidoc.js
//
// apidoc.js is published by every Proxmox instance and by the public docs site,
// e.g. https://pve.proxmox.com/pve-docs/api-viewer/apidoc.js
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kaiyga/proxmox-mcp/pkg/proxmox/apidoc"
)

func main() {
	product := flag.String("product", "", "product name, e.g. pve")
	in := flag.String("in", "", "path to apidoc.js")
	out := flag.String("out", "internal/catalogdata", "output directory")
	flag.Parse()
	if *product == "" || *in == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*product, *in, *out); err != nil {
		fmt.Fprintln(os.Stderr, "genapidoc:", err)
		os.Exit(1)
	}
}

func run(product, in, out string) error {
	src, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	routes, err := apidoc.Parse(bytes.NewReader(src))
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	// One route per line keeps diffs between Proxmox releases readable.
	buf.WriteString("[\n")
	for i, r := range routes {
		b, err := json.Marshal(r)
		if err != nil {
			return err
		}
		buf.Write(b)
		if i < len(routes)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("]\n")

	fmt.Fprintf(os.Stderr, "%s: %d routes\n", product, len(routes))
	return os.WriteFile(filepath.Join(out, product+".json"), buf.Bytes(), 0o644)
}
