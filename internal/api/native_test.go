package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNativeDispatchAndIsolation(t *testing.T) {
	s := studioTestServer(t)
	for _, path := range []string{"https://attacker.example/api/setup-status", "//attacker.example/api/setup-status", "/api/pair", "/", "/api/setup-status#fragment"} {
		status, _ := s.Invoke("GET", path, "")
		if status != 400 {
			t.Fatalf("accepted %q: %d", path, status)
		}
	}
	if status, _ := s.Invoke("DELETE", "/api/studio/draft?scope=local", ""); status != 400 {
		t.Fatal("invalid method accepted")
	}
	if status, _ := s.Invoke("GET", "/api/setup-status", ""); status != 200 {
		t.Fatalf("status request: %d", status)
	}
	payload, _ := json.Marshal(map[string]interface{}{"draft": testDraft(), "revision": 0})
	if status, body := s.Invoke("PUT", "/api/studio/draft?scope=local", string(payload)); status != 200 {
		t.Fatalf("save failed: %d %s", status, body)
	}
	if status, _ := s.Invoke("PUT", "/api/studio/draft?scope=local", string(payload)); status != 409 {
		t.Fatal("stale native save did not conflict")
	}
	status, body := s.Invoke("GET", "/api/studio/draft?scope=local", "")
	if status != 200 || !strings.Contains(body, "My server") {
		t.Fatalf("native load failed: %d %s", status, body)
	}
	if status, _ := s.Invoke("POST", "/api/bot/connect", ""); status != 400 {
		t.Fatal("connection without credentials accepted")
	}
	html := s.NativeHTML()
	if strings.Contains(html, "{{STUDIO_TOKEN}}") || !strings.Contains(html, "default-src 'none'") {
		t.Fatal("native page bootstrap is incomplete")
	}
}
