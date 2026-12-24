package config

import (
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoad(t *testing.T) {
	var warns []string
	c, err := Load([]string{"--areas", "pve/nodes"}, env(map[string]string{
		"PVE_URL": "https://pve.example.com:8006", "PVE_API_TOKEN": "u@pam!t=s3cret-pve",
		"PBS_URL": "https://pbs.example.com:8007", "PBS_API_TOKEN": "u@pam!t=s3cret-pbs", // wrong separator for PBS
		"PBS_TLS_SERVER_NAME": "pbs.internal",
	}), func(m string) { warns = append(warns, m) })
	if err != nil || len(c.Products) != 2 || c.ServerNames["pbs"] != "pbs.internal" || len(c.Areas) != 1 {
		t.Fatalf("got %+v, %v", c, err)
	}
	if len(warns) != 1 || !strings.Contains(warns[0], "PBS_API_TOKEN") {
		t.Fatalf("warnings: %v", warns)
	}
	for _, w := range warns {
		if strings.Contains(w, "s3cret") {
			t.Fatal("warning leaks the token")
		}
	}
}

func TestLoadDisabledProducts(t *testing.T) {
	var warns []string
	_, err := Load(nil, env(map[string]string{"PVE_URL": "https://pve.example.com:8006"}), func(m string) { warns = append(warns, m) })
	if err == nil || len(warns) != 1 {
		t.Fatalf("want error and one warning, got %v %v", err, warns)
	}
	if _, err := Load(nil, env(map[string]string{"PVE_URL": "http://pve.example.com", "PVE_API_TOKEN": "x"}), func(string) {}); err == nil {
		t.Fatal("non-https URL must be rejected")
	}
}
