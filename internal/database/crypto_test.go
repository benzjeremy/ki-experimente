package database

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCredentialKeyIsolationAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.SetSetting("discord_token", "test-secret"); err != nil {
		t.Fatal(err)
	}
	var stored string
	if err = db.conn.QueryRow("SELECT value FROM settings WHERE key='discord_token'").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored, "enc:v2:") {
		t.Fatal("new token did not use random key format")
	}
	if _, err = db.decryptSecret("enc:v2:00:00"); err == nil {
		t.Fatal("invalid nonce accepted")
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if value, err := db.GetSetting("discord_token"); err != nil || value != "test-secret" {
		t.Fatalf("reopen failed: %v", err)
	}
	other, err := Open(filepath.Join(t.TempDir(), "other.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err = other.decryptSecret(stored); err == nil {
		t.Fatal("different database key decrypted token")
	}
	info, err := os.Stat(path + ".key")
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("credential key is not private")
	}
}

func TestLegacyCredentialMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.conn.Exec("INSERT INTO settings(key,value) VALUES('discord_token','legacy-test-secret')"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	value, err := db.GetSetting("discord_token")
	if err != nil || value != "legacy-test-secret" {
		t.Fatalf("legacy token lost: %v", err)
	}
	var raw string
	db.conn.QueryRow("SELECT value FROM settings WHERE key='discord_token'").Scan(&raw)
	if !strings.HasPrefix(raw, "enc:v2:") {
		t.Fatal("legacy token did not migrate")
	}
}
