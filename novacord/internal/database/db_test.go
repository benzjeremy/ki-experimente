package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDatabaseLifecycleAndEconomy(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "novacord_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	dbPath := filepath.Join(tmpDir, "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// 1. Initial Balance Test
	bal, err := db.GetBalance("user123", "guild456")
	if err != nil {
		t.Fatalf("GetBalance failed: %v", err)
	}
	if bal != 1000 {
		t.Errorf("expected initial balance 1000, got %d", bal)
	}

	// 2. Update Balance Test
	newBal, err := db.UpdateBalance("user123", "guild456", 250)
	if err != nil {
		t.Fatalf("UpdateBalance failed: %v", err)
	}
	if newBal != 1250 {
		t.Errorf("expected balance 1250, got %d", newBal)
	}

	// 3. Negative Balance / Insufficient funds Test
	_, err = db.UpdateBalance("user123", "guild456", -2000)
	if err == nil {
		t.Errorf("expected insufficient balance error, got nil")
	}

	// 4. Guild Config Test
	cfg := &GuildConfig{
		GuildID:             "guild456",
		VerifyRoleID:        "role_member",
		VerifyChannelID:     "ch_verify",
		BotRoleID:           "role_bot",
		TempVoiceHubID:      "ch_voice_hub",
		TempVoiceCategoryID: "cat_voice",
		ModLogChannelID:     "ch_mod_logs",
	}
	if err := db.SaveGuildConfig(cfg); err != nil {
		t.Fatalf("SaveGuildConfig failed: %v", err)
	}

	loadedCfg, err := db.GetGuildConfig("guild456")
	if err != nil {
		t.Fatalf("GetGuildConfig failed: %v", err)
	}
	if loadedCfg.VerifyRoleID != "role_member" || loadedCfg.TempVoiceHubID != "ch_voice_hub" {
		t.Errorf("loaded config does not match saved config: %+v", loadedCfg)
	}

	// 5. Temp Channel Tracking Test
	if err := db.AddTempChannel("temp_ch_1", "guild456", "user123"); err != nil {
		t.Fatalf("AddTempChannel failed: %v", err)
	}
	isTemp, err := db.IsTempChannel("temp_ch_1")
	if err != nil || !isTemp {
		t.Errorf("expected true for IsTempChannel, got %v (err: %v)", isTemp, err)
	}
	if err := db.RemoveTempChannel("temp_ch_1"); err != nil {
		t.Fatalf("RemoveTempChannel failed: %v", err)
	}
	isTempAfter, _ := db.IsTempChannel("temp_ch_1")
	if isTempAfter {
		t.Errorf("expected false for IsTempChannel after deletion")
	}
}

func TestEncryptedSettings(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "novacord_crypto_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	db, err := Open(filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	secretToken := "MTA5ODc2NTQzMjEw.SuperSecretDiscordBotToken.xyz"
	if err := db.SaveCredentialsTx(secretToken, "12345678", "Testing Status"); err != nil {
		t.Fatalf("SaveCredentialsTx failed: %v", err)
	}

	// 1. In DB, the raw value in settings table must NOT be the plaintext token
	var rawVal string
	if err := db.conn.QueryRow(`SELECT value FROM settings WHERE key = 'discord_token'`).Scan(&rawVal); err != nil {
		t.Fatal(err)
	}
	if rawVal == secretToken {
		t.Errorf("expected encrypted token in DB, but found plaintext: %s", rawVal)
	}

	// 2. GetSetting transparently returns decrypted token
	decrypted, err := db.GetSetting("discord_token")
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if decrypted != secretToken {
		t.Errorf("expected decrypted %s, got %s", secretToken, decrypted)
	}
}

func TestTicketsAndTranscripts(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "novacord_tickets_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	db, err := Open(filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// 1. Ticket counter test
	num1, err := db.GetNextTicketNumber("guild1")
	if err != nil || num1 != 1 {
		t.Fatalf("expected ticket 1, got %d (err: %v)", num1, err)
	}
	num2, err := db.GetNextTicketNumber("guild1")
	if err != nil || num2 != 2 {
		t.Fatalf("expected ticket 2, got %d", num2)
	}

	// 2. Create ticket
	err = db.CreateTicket("t-001", "guild1", "ch_123", "user_1", "Hilfe bei Login")
	if err != nil {
		t.Fatalf("CreateTicket failed: %v", err)
	}

	record, err := db.GetTicketByChannel("ch_123")
	if err != nil {
		t.Fatalf("GetTicketByChannel failed: %v", err)
	}
	if record.Subject != "Hilfe bei Login" || record.Status != "open" {
		t.Errorf("unexpected ticket record: %+v", record)
	}

	// 3. Claim ticket
	if err := db.ClaimTicket("ch_123", "mod_99"); err != nil {
		t.Fatal(err)
	}
	record, _ = db.GetTicketByChannel("ch_123")
	if record.Status != "claimed" || record.ClaimedBy != "mod_99" {
		t.Errorf("expected claimed ticket, got %+v", record)
	}

	// 4. Save and fetch transcript (valid for 24h)
	content := "User: Hallo, ich brauche Hilfe.\nMod: Wie kann ich helfen?"
	if err := db.SaveTicketTranscript("t-001", "guild1", content); err != nil {
		t.Fatal(err)
	}

	savedContent, err := db.GetTicketTranscript("t-001")
	if err != nil || savedContent != content {
		t.Fatalf("expected transcript %q, got %q (err: %v)", content, savedContent, err)
	}

	// 5. Cleanup expired transcripts (none expired yet)
	deleted, err := db.CleanupExpiredTranscripts()
	if err != nil || deleted != 0 {
		t.Fatalf("expected 0 deleted, got %d", deleted)
	}
}
