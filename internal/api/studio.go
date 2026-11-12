package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/benzjeremy/novacord/internal/database"
)

func writeStudioError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// The desktop page bootstraps a per-process capability. Cross-origin pages cannot
// read it, and every API call must present it in a custom header.
func (s *Server) studioSecurity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:"+s.port && r.Host != "localhost:"+s.port {
			writeStudioError(w, http.StatusForbidden, "Unzulässiger Host.")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			writeStudioError(w, http.StatusForbidden, "Unzulässiger Ursprung.")
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'nonce-"+s.studioToken+"'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Studio-Token")), []byte(s.studioToken)) != 1 {
			writeStudioError(w, http.StatusUnauthorized, "Sitzung abgelaufen. Bitte die App neu öffnen.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type DraftRole = database.DraftRole
type DraftChannel = database.DraftChannel
type DraftCategory = database.DraftCategory
type StudioDraft = database.StudioDraft

var scopePattern = regexp.MustCompile(`^(local|[0-9]{5,24})$`)

func (s *Server) handleDraft(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	scope := r.URL.Query().Get("scope")
	if !scopePattern.MatchString(scope) {
		writeStudioError(w, 400, "Ungültiger Arbeitsbereich.")
		return
	}
	switch r.Method {
	case http.MethodGet:
		doc, rev, err := s.db.GetDraft(scope)
		if err != nil {
			writeStudioError(w, 500, "Entwurf konnte nicht geladen werden.")
			return
		}
		if doc != nil {
			var d StudioDraft
			if err := json.Unmarshal(doc, &d); err == nil {
				d.Normalize()
				doc, _ = json.Marshal(d)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"draft": doc, "revision": rev})
	case http.MethodPut:
		var req struct {
			Revision int64       `json:"revision"`
			Draft    StudioDraft `json:"draft"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			writeStudioError(w, 400, "Ungültiges JSON.")
			return
		}
		req.Draft.Normalize()
		if !req.Draft.Valid() || req.Revision < 0 {
			writeStudioError(w, 400, "Ungültiger Entwurf: Namen, Rollen und Kanäle prüfen.")
			return
		}
		if decoder.Decode(&struct{}{}) != io.EOF {
			writeStudioError(w, 400, "Ungültiges JSON.")
			return
		}
		doc, err := json.Marshal(req.Draft)
		if err != nil {
			writeStudioError(w, 400, "Entwurf konnte nicht gelesen werden.")
			return
		}
		rev, err := s.db.SaveDraft(scope, doc, req.Revision)
		if errors.Is(err, database.ErrDraftConflict) {
			writeStudioError(w, 409, "Dieser Entwurf wurde in einem anderen Fenster geändert. Exportiere deine Änderungen und lade die App neu.")
			return
		}
		if err != nil {
			writeStudioError(w, 500, "Speichern fehlgeschlagen. Deine Änderungen bleiben im Editor erhalten.")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"revision": rev, "saved": true})
	default:
		w.Header().Set("Allow", "GET, PUT")
		writeStudioError(w, 405, "Methode nicht unterstützt.")
	}
}
