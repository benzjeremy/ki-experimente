package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

var ErrDraftConflict = errors.New("draft revision conflict")

type DraftRole struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type DraftChannel struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	RoleIDs []string `json:"role_ids"`
}

type DraftCategory struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	X        int            `json:"x"`
	Y        int            `json:"y"`
	Channels []DraftChannel `json:"channels"`
}

type StudioDraft struct {
	Version    int             `json:"version"`
	Name       string          `json:"name"`
	Roles      []DraftRole     `json:"roles"`
	Categories []DraftCategory `json:"categories"`
}

func (d *StudioDraft) Normalize() {
	if d.Roles == nil {
		d.Roles = []DraftRole{}
	}
	if d.Categories == nil {
		d.Categories = []DraftCategory{}
	}
	for i := range d.Categories {
		if d.Categories[i].Channels == nil {
			d.Categories[i].Channels = []DraftChannel{}
		}
		for j := range d.Categories[i].Channels {
			if d.Categories[i].Channels[j].RoleIDs == nil {
				d.Categories[i].Channels[j].RoleIDs = []string{}
			}
		}
	}
}

var ColorPattern = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)
var IDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,80}$`)

func (d StudioDraft) Valid() bool {
	if d.Version != 1 || strings.TrimSpace(d.Name) == "" || len(d.Name) > 320 || len(d.Roles) > 100 || len(d.Categories) > 100 {
		return false
	}
	ids := map[string]bool{}
	roles := map[string]bool{}
	check := func(id, name string) bool {
		if !IDPattern.MatchString(id) || ids[id] || strings.TrimSpace(name) == "" || len(name) > 400 {
			return false
		}
		ids[id] = true
		return true
	}
	for _, r := range d.Roles {
		if !check(r.ID, r.Name) || !ColorPattern.MatchString(r.Color) {
			return false
		}
		roles[r.ID] = true
	}
	count := 0
	for _, c := range d.Categories {
		if !check(c.ID, c.Name) || c.X < 0 || c.X > 2400 || c.Y < 0 || c.Y > 2400 {
			return false
		}
		for _, ch := range c.Channels {
			count++
			if count > 500 || !check(ch.ID, ch.Name) || (ch.Type != "text" && ch.Type != "voice") {
				return false
			}
			seen := map[string]bool{}
			for _, roleID := range ch.RoleIDs {
				if !roles[roleID] || seen[roleID] {
					return false
				}
				seen[roleID] = true
			}
		}
	}
	return true
}

func (db *DB) GetDraft(scope string) (json.RawMessage, int64, error) {
	var document string
	var revision int64
	err := db.conn.QueryRow("SELECT document, revision FROM studio_drafts WHERE scope = ?", scope).Scan(&document, &revision)
	if err == sql.ErrNoRows {
		return nil, 0, nil
	}
	return json.RawMessage(document), revision, err
}

func (db *DB) GetParsedDraft(scope string) (*StudioDraft, int64, error) {
	raw, rev, err := db.GetDraft(scope)
	if err != nil || raw == nil {
		return nil, rev, err
	}
	var d StudioDraft
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, rev, err
	}
	d.Normalize()
	return &d, rev, nil
}

// SaveDraft compares the revision inside the transaction to prevent lost updates.
func (db *DB) SaveDraft(scope string, document []byte, expected int64) (int64, error) {
	tx, err := db.conn.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var current int64
	err = tx.QueryRow("SELECT revision FROM studio_drafts WHERE scope = ?", scope).Scan(&current)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	if current != expected {
		return current, ErrDraftConflict
	}
	_, err = tx.Exec(`INSERT INTO studio_drafts (scope, document, revision) VALUES (?, ?, ?)
	ON CONFLICT(scope) DO UPDATE SET document = excluded.document, revision = excluded.revision`, scope, string(document), current+1)
	if err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return current + 1, nil
}
