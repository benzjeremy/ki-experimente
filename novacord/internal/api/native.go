package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/benzjeremy/novacord/internal/bot"
	"github.com/benzjeremy/novacord/internal/gui"
)

type memoryResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *memoryResponse) Header() http.Header { return w.header }
func (w *memoryResponse) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}
func (w *memoryResponse) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = 200
	}
	return w.body.Write(p)
}

// Invoke dispatches the same validated handlers in memory, without opening a socket.
func (s *Server) Invoke(method, path, body string) (int, string) {
	u, err := url.Parse(path)
	allowed := map[string]string{
		"/api/setup-status": "GET", "/api/guilds": "GET", "/api/studio/draft": "GET PUT",
		"/api/save-credentials": "POST", "/api/bot/connect": "POST", "/api/guilds/deploy": "POST", "/api/guilds/modules": "GET PUT",
	}
	if err != nil || u.IsAbs() || u.Host != "" || u.Fragment != "" || !strings.Contains(" "+allowed[u.Path]+" ", " "+method+" ") || allowed[u.Path] == "" || len(body) > 256*1024 {
		return 400, `{"error":"Invalid application request"}`
	}
	r, err := http.NewRequest(method, "http://127.0.0.1:"+s.port+path, strings.NewReader(body))
	if err != nil {
		return 400, `{"error":"Invalid application request"}`
	}
	r.Header.Set("X-Studio-Token", s.studioToken)
	r.Header.Set("Content-Type", "application/json")
	w := &memoryResponse{header: make(http.Header)}
	s.Handler().ServeHTTP(w, r)
	return w.status, w.body.String()
}

func (s *Server) NativeHTML() string {
	page := strings.ReplaceAll(gui.GetStudioHTML(), "{{STUDIO_TOKEN}}", s.studioToken)
	csp := "default-src 'none'; script-src 'nonce-" + s.studioToken + "'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'"
	return strings.Replace(page, "<title>", "<meta http-equiv=\"Content-Security-Policy\" content=\""+csp+"\"><title>", 1)
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeStudioError(w, 405, "Methode nicht unterstützt.")
		return
	}
	token, err := s.db.GetSetting("discord_token")
	if err != nil {
		writeStudioError(w, 500, "Das gespeicherte Token konnte nicht gelesen werden.")
		return
	}
	if token == "" {
		writeStudioError(w, 400, "Bitte zuerst ein Bot-Token speichern.")
		return
	}
	appID, err := s.db.GetSetting("discord_app_id")
	if err != nil {
		writeStudioError(w, 500, "Die Application-ID konnte nicht gelesen werden.")
		return
	}
	if s.bot != nil {
		_ = s.bot.Close()
		s.bot = nil
	}
	b, err := bot.New(bot.Config{Token: token, AppID: appID}, s.db)
	if err == nil {
		err = b.Start()
	}
	if err != nil {
		if b != nil {
			_ = b.Close()
		}
		writeStudioError(w, 502, "Discord-Verbindung fehlgeschlagen. Token, Bot-Intents und Internetverbindung prüfen.")
		return
	}
	s.bot = b
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"connected": true})
}

func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bot != nil {
		_ = s.bot.Close()
		s.bot = nil
	}
}
