// Command genapidoc converts a product's apidoc.js into the embedded route catalog.
//
//	go run ./tools/genapidoc -product pve -in apidoc.js
//
// apidoc.js is published by every Proxmox instance and by the public docs site,
// e.g. https://pve.proxmox.com/pve-docs/api-viewer/apidoc.js
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"proxmox-mcp/pkg/proxmox/apidoc"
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
	f, err := os.Open(in)
	if err != nil {
		return err
	}
	defer f.Close()
	routes, err := apidoc.Parse(f)
	if err != nil {
		return err
	}

	o, err := os.Create(filepath.Join(out, product+".json"))
	if err != nil {
		return err
	}
	defer o.Close()
	w := bufio.NewWriter(o)
	// One route per line keeps diffs between Proxmox releases readable.
	w.WriteString("[\n")
	for i, r := range routes {
		b, err := json.Marshal(r)
		if err != nil {
			return err
		}
		w.Write(b)
		if i < len(routes)-1 {
			w.WriteByte(',')
		}
		w.WriteByte('\n')
	}
	w.WriteString("]\n")
	fmt.Fprintf(os.Stderr, "%s: %d routes\n", product, len(routes))
	return w.Flush()
}
