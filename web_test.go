package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil { t.Fatal(err) }
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara1276" || health["porta"] != float64(12760) {
		t.Fatalf("health %+v", health)
	}
	resp, err = http.Post(srv.URL+"/api/diagnose", "application/json", strings.NewReader(`{"skills":[{"skill":"Excel","required":4,"current":2,"people":10,"criticality":3}]}`))
	if err != nil || resp.StatusCode != 200 { t.Fatalf("post %v %v", resp, err) }
	resp, _ = http.Post(srv.URL+"/api/diagnose", "application/json", strings.NewReader(`{}`))
	if resp.StatusCode != 400 { t.Fatalf("invalid must be 400, got %d", resp.StatusCode) }
}
func TestTrilingualPage(t *testing.T) {
	start := strings.Index(paginaHTML, `id="i18n-data"`)
	seg := paginaHTML[start:]
	jstart := strings.Index(seg, ">") + 1
	jend := strings.Index(seg, "</script>")
	var data map[string]map[string]string
	if err := json.Unmarshal([]byte(seg[jstart:jend]), &data); err != nil { t.Fatal(err) }
	if len(data) != 3 { t.Fatalf("langs %d", len(data)) }
	for lg, dict := range data {
		if len(dict) != len(data["en"]) { t.Fatalf("%s keys %d vs en %d", lg, len(dict), len(data["en"])) }
		for k, v := range dict { if strings.TrimSpace(v) == "" { t.Fatalf("%s.%s empty", lg, k) } }
	}
	for _, lg := range []string{"en", "pt", "es"} {
		if !strings.Contains(paginaHTML, `data-lang="`+lg+`"`) { t.Fatalf("selector %s", lg) }
	}
	if !strings.Contains(paginaHTML, `localStorage.getItem("ara1276-lang") || "en"`) { t.Fatal("EN default") }
	if !strings.Contains(paginaHTML, `localStorage.setItem("ara1276-lang"`) { t.Fatal("save preference") }
	if !strings.Contains(paginaHTML, `<html lang="en">`) { t.Fatal("html lang en") }
	if strings.Contains(paginaHTML, "https://") { t.Fatal("external resource") }
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		head := string(b)
		if len(head) > 1200 { head = head[:1200] }
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if other != f && !strings.Contains(head, other) { t.Fatalf("%s must link %s", f, other) }
		}
		if !strings.Contains(string(b), "assets/demo.gif") { t.Fatalf("%s demo.gif", f) }
		if !strings.Contains(string(b), "127.0.0.1:12760") { t.Fatalf("%s port", f) }
	}
}
