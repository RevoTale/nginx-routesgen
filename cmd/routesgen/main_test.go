package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateAndCheck(t *testing.T) {
	t.Parallel()

	out := filepath.Join(t.TempDir(), "out")
	config := filepath.Join("..", "..", "testdata", "masked-routes.yml")
	if err := run(config, out, true); err == nil || !strings.Contains(err.Error(), "generated files are out of date") {
		t.Fatalf("expected missing output, got %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("check must leave the output directory absent: %v", err)
	}
	if err := run(config, out, false); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"nginx.conf":                                "include /etc/nginx/conf.d/routes/*.conf;",
		"includes/server-common.conf":               "include /etc/nginx/includes/server.d/*.conf;",
		"includes/ssl-common.conf":                  "ssl_certificate /etc/nginx/certs/fullchain.pem;",
		"includes/http-edge.conf":                   "resolver 127.0.0.11",
		"includes/proxy-common.conf":                "proxy_cache sharedcache;",
		"templates/routes/10-landing.conf.template": "include /etc/nginx/includes/proxy-common.conf;",
	} {
		data, err := os.ReadFile(filepath.Join(out, path))
		if err != nil || !strings.Contains(string(data), want) {
			t.Errorf("%s: expected %q, read error %v", path, want, err)
		}
	}
	if err := run(config, out, true); err != nil {
		t.Fatal(err)
	}

	stale := filepath.Join(out, "templates", "routes", "stale.conf.template")
	base := filepath.Join(out, "includes", "proxy-common.conf")
	custom := filepath.Join(out, "includes", "custom.conf")
	for _, path := range []string{stale, base, custom} {
		if err := os.WriteFile(path, []byte("changed"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(config, out, true); err == nil || !strings.Contains(err.Error(), stale) || !strings.Contains(err.Error(), base) {
		t.Fatalf("expected both template and base drift, got %v", err)
	}
	for _, path := range []string{stale, base, custom} {
		if data, err := os.ReadFile(path); err != nil || string(data) != "changed" {
			t.Fatalf("check modified %s", path)
		}
	}
	if err := run(config, out, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("expected stale file to be removed, got %v", err)
	}
	if data, err := os.ReadFile(custom); err != nil || string(data) != "changed" {
		t.Fatal("custom include must survive regeneration")
	}
	if err := run(config, out, true); err != nil {
		t.Fatal(err)
	}
}
