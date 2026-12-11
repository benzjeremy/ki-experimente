package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/benzjeremy/novacord/internal/database"
)

func setupTestServer(t *testing.T) (*Server, func()) {
	tmpDB := "/tmp/novacord_test_api.db"
	_ = os.Remove(tmpDB)

	db, err := database.Open(tmpDB)
	if err != nil {
		t.Fatalf("Failed to open test DB: %v", err)
	}

	srv := NewServer("8089", "1337", nil, db)
	cleanup := func() {
		_ = db.Close()
		_ = os.Remove(tmpDB)
	}
	return srv, cleanup
}

func TestSetupStatusEndpoint(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/setup-status", nil)
	rec := httptest.NewRecorder()

	srv.handleSetupStatus(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", rec.Code)
	}

	var res map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}
	if res["configured"] != false {
		t.Errorf("Expected configured=false initially, got %v", res["configured"])
	}
}

func TestSaveCredentialsEndpoint(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	payload := map[string]string{
		"token":   "MTA5ODc2NTQzMjEw.TestToken.XYZ",
		"app_id":  "1234567890",
		"status":  "Test Status Text",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/save-credentials", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	srv.handleSaveCredentials(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", rec.Code)
	}

	// Verify status after save
	reqStatus := httptest.NewRequest(http.MethodGet, "/api/setup-status", nil)
	recStatus := httptest.NewRecorder()
	srv.handleSetupStatus(recStatus, reqStatus)

	var res map[string]interface{}
	_ = json.Unmarshal(recStatus.Body.Bytes(), &res)
	if res["configured"] != true {
		t.Errorf("Expected configured=true after saving token, got %v", res["configured"])
	}
}

func TestGuildsAndModulesEndpoints(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	// 1. Guilds List
	reqG := httptest.NewRequest(http.MethodGet, "/api/guilds", nil)
	recG := httptest.NewRecorder()
	srv.handleGuildsList(recG, reqG)

	if recG.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", recG.Code)
	}

	// 2. Modules GET
	reqM := httptest.NewRequest(http.MethodGet, "/api/guilds/modules?guild_id=1502840745734832150", nil)
	recM := httptest.NewRecorder()
	srv.handleGuildModules(recM, reqM)

	if recM.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", recM.Code)
	}

	// 3. Module PUT
	modPayload := map[string]interface{}{
		"module_key": "verify",
		"enabled":    true,
		"config":     map[string]interface{}{"role_id": "999"},
	}
	modBody, _ := json.Marshal(modPayload)
	reqPut := httptest.NewRequest(http.MethodPut, "/api/guilds/modules?guild_id=1502840745734832150", bytes.NewReader(modBody))
	recPut := httptest.NewRecorder()
	srv.handleGuildModules(recPut, reqPut)

	if recPut.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK on module update, got %d", recPut.Code)
	}
}
