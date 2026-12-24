package filter

import (
	"context"
	"strings"
	"testing"
)

const sample = `[{"vmid":100,"name":"a","status":"running"},{"vmid":101,"name":"b","status":"stopped"}]`

func TestApply(t *testing.T) {
	res, err := Apply(context.Background(), []byte(sample), `.[] | select(.status=="running") | .vmid`, 1000)
	if err != nil || res.Output != "100" || res.InputItems != 2 || res.Truncated {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestApplyDefaultIdentity(t *testing.T) {
	res, err := Apply(context.Background(), []byte(`{"a":1}`), "", 1000)
	if err != nil || res.Output != `{"a":1}` || res.InputItems != -1 {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestApplyTruncates(t *testing.T) {
	res, err := Apply(context.Background(), []byte(sample), ".", 20)
	if err != nil || !res.Truncated || len(res.Output) > 20 {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestApplyInfiniteStopsAtLimit(t *testing.T) {
	res, err := Apply(context.Background(), []byte(`1`), `repeat(1)`, 50)
	if err != nil || !res.Truncated {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestSandbox(t *testing.T) {
	t.Setenv("PVE_SECRET_PROBE", "leak")
	for _, expr := range []string{`$ENV.PVE_SECRET_PROBE`, `env.PVE_SECRET_PROBE`, `$ENV|length`} {
		res, err := Apply(context.Background(), []byte(`1`), expr, 100)
		if err != nil || strings.Contains(res.Output, "leak") || (expr == `$ENV|length` && res.Output != "0") {
			t.Errorf("%s: got %+v, %v", expr, res, err)
		}
	}
	if _, err := Apply(context.Background(), []byte(`1`), `input`, 100); err == nil {
		t.Error("input must fail")
	}
	if _, err := Apply(context.Background(), []byte(`1`), `import "x" as x; .`, 100); err == nil {
		t.Error("import must fail")
	}
}

func TestBadExpression(t *testing.T) {
	if _, err := Apply(context.Background(), []byte(`1`), `.[`, 100); err == nil {
		t.Error("want parse error")
	}
}
