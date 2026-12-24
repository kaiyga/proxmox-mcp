// Package filter applies a sandboxed jq expression to API data and caps the output.
package filter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/itchyny/gojq"

	"github.com/kaiyga/proxmox-mcp/internal/models"
)

const timeout = 5 * time.Second

// Apply runs expr (default ".") over data and returns at most limit bytes of output.
// Multiple results are joined by newlines. The program has no access to the
// environment, files, or input.
func Apply(ctx context.Context, data []byte, expr string, limit int) (models.Result, error) {
	var in any
	if err := json.Unmarshal(data, &in); err != nil {
		return models.Result{}, fmt.Errorf("decode data: %w", err)
	}
	res := models.Result{InputItems: -1}
	if arr, ok := in.([]any); ok {
		res.InputItems = len(arr)
	}

	if strings.TrimSpace(expr) == "" {
		expr = "."
	}
	query, err := gojq.Parse(expr)
	if err != nil {
		return res, fmt.Errorf("filter: %w", err)
	}
	code, err := gojq.Compile(query, gojq.WithEnvironLoader(func() []string { return nil }))
	if err != nil {
		return res, fmt.Errorf("filter: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var out strings.Builder
	iter := code.RunWithContext(ctx, in)
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if err, isErr := v.(error); isErr {
			return res, fmt.Errorf("filter: %w", err)
		}
		b, err := gojq.Marshal(v)
		if err != nil {
			return res, fmt.Errorf("filter: %w", err)
		}
		if out.Len() > 0 {
			out.WriteByte('\n')
		}
		out.Write(b)
		if out.Len() > limit {
			res.Truncated = true
			break
		}
	}

	res.Output = out.String()
	if res.Truncated {
		res.Output = cut(res.Output, limit)
	}
	return res, nil
}

// cut trims s to at most n bytes without splitting a UTF-8 sequence.
func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
