package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeployLayoutOfflineError(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	payload := map[string]interface{}{
		"guild_id": "123456789",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/guilds/deploy", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	srv.handleDeployLayout(rec, req)

	// Since bot is nil / offline in setupTestServer, must return 503 Service Unavailable
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 Service Unavailable when bot is offline, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDeployLayoutMissingGuildID(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	payload := map[string]interface{}{
		"guild_id": "",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/guilds/deploy", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	srv.handleDeployLayout(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for missing guild_id, got %d", rec.Code)
	}
}
