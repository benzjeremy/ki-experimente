package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/benzjeremy/novacord/internal/database"
)

func studioTestServer(t *testing.T) *Server {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "studio.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewServer("8080", "test-pairing", nil, db)
}

func testDraft() StudioDraft {
	return StudioDraft{Version: 1, Name: "My server", Roles: []DraftRole{{ID: "member", Name: "Member", Color: "#aabbcc"}}, Categories: []DraftCategory{{ID: "community", Name: "Community", X: 280, Y: 40, Channels: []DraftChannel{{ID: "general", Name: "general", Type: "text", RoleIDs: []string{"member"}}}}}}
}

func TestStudioDraftRoundTripAndConflict(t *testing.T) {
	s := studioTestServer(t)
	put := func(d StudioDraft, revision int) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]interface{}{"draft": d, "revision": revision})
		r := httptest.NewRequest(http.MethodPut, "/api/studio/draft?scope=local", bytes.NewReader(body))
		w := httptest.NewRecorder()
		s.handleDraft(w, r)
		return w
	}
	if w := put(testDraft(), 0); w.Code != 200 {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	w := httptest.NewRecorder()
	s.handleDraft(w, httptest.NewRequest(http.MethodGet, "/api/studio/draft?scope=local", nil))
	var loaded struct {
		Draft    StudioDraft
		Revision int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.Revision != 1 || loaded.Draft.Categories[0].Channels[0].RoleIDs[0] != "member" {
		t.Fatalf("incorrect persisted draft: %+v", loaded)
	}
	if w := put(testDraft(), 0); w.Code != 409 {
		t.Fatalf("stale save should conflict: %d", w.Code)
	}
	if w := put(testDraft(), 1); w.Code != 200 {
		t.Fatalf("current save failed: %d", w.Code)
	}
	other := httptest.NewRecorder()
	s.handleDraft(other, httptest.NewRequest(http.MethodGet, "/api/studio/draft?scope=1234567890", nil))
	var empty struct {
		Draft    *StudioDraft
		Revision int
	}
	_ = json.Unmarshal(other.Body.Bytes(), &empty)
	if empty.Draft != nil || empty.Revision != 0 {
		t.Fatal("draft leaked into another workspace")
	}
}

func TestStudioDraftValidation(t *testing.T) {
	cases := []struct {
		name  string
		alter func(*StudioDraft)
	}{
		{"unknown role", func(d *StudioDraft) { d.Categories[0].Channels[0].RoleIDs = []string{"missing"} }},
		{"duplicate id", func(d *StudioDraft) { d.Categories[0].ID = "member" }},
		{"style injection", func(d *StudioDraft) { d.Roles[0].Color = "red;background:url(https://example.com)" }},
		{"invalid channel", func(d *StudioDraft) { d.Categories[0].Channels[0].Type = "admin" }},
		{"empty name", func(d *StudioDraft) { d.Name = " " }},
		{"invalid position", func(d *StudioDraft) { d.Categories[0].X = -1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := testDraft()
			tc.alter(&d)
			if d.Valid() {
				t.Fatal("invalid draft accepted")
			}
		})
	}
}

func TestStudioSecurity(t *testing.T) {
	s := studioTestServer(t)
	h := s.studioSecurity(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, tc := range []struct {
		name, host, origin, token string
		want                      int
	}{
		{"valid", "127.0.0.1:8080", "http://127.0.0.1:8080", s.studioToken, 204},
		{"missing token", "127.0.0.1:8080", "", "", 401},
		{"wrong token", "127.0.0.1:8080", "", "wrong", 401},
		{"dns rebinding", "attacker.example:8080", "", s.studioToken, 403},
		{"foreign origin", "127.0.0.1:8080", "https://attacker.example", s.studioToken, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "http://"+tc.host+"/api/studio/draft?scope=local", nil)
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("X-Studio-Token", tc.token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("got %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestNullArrayNormalization(t *testing.T) {
	s := studioTestServer(t)
	// Send JSON where roles and channels have null or missing arrays
	payload := `{"revision":0,"draft":{"version":1,"name":"Server Without Roles","roles":null,"categories":[{"id":"cat1","name":"Category","x":100,"y":100,"channels":null}]}}`
	r := httptest.NewRequest(http.MethodPut, "/api/studio/draft?scope=local", bytes.NewBufferString(payload))
	w := httptest.NewRecorder()
	s.handleDraft(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for normalized null arrays, got %d: %s", w.Code, w.Body.String())
	}

	// Verify on GET that arrays are returned as [] and not null
	rGet := httptest.NewRequest(http.MethodGet, "/api/studio/draft?scope=local", nil)
	wGet := httptest.NewRecorder()
	s.handleDraft(wGet, rGet)

	var res struct {
		Draft StudioDraft `json:"draft"`
	}
	if err := json.Unmarshal(wGet.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Draft.Roles == nil || res.Draft.Categories[0].Channels == nil {
		t.Fatalf("expected non-null slices, got roles=%v, channels=%v", res.Draft.Roles, res.Draft.Categories[0].Channels)
	}
}

