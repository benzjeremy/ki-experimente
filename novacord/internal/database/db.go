package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn      *sql.DB
	secretKey []byte
}

type GuildConfig struct {
	GuildID             string
	VerifyRoleID        string
	VerifyChannelID     string
	BotRoleID           string
	TempVoiceHubID      string
	TempVoiceCategoryID string
	ModLogChannelID     string
}

func Open(dbPath string) (*DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}
	secretKey, err := loadSecretKey(dbPath + ".key")
	if err != nil {
		return nil, fmt.Errorf("cannot load credential key: %w", err)
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	conn.SetMaxOpenConns(1) // SQLite single writer optimization

	db := &DB{conn: conn, secretKey: secretKey}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	if err := os.Chmod(dbPath, 0600); err != nil {
		conn.Close()
		return nil, err
	}
	// Migrate legacy plaintext or deterministic v1 ciphertext without losing credentials.
	var stored string
	err = conn.QueryRow(`SELECT value FROM settings WHERE key='discord_token'`).Scan(&stored)
	if err != nil && err != sql.ErrNoRows {
		conn.Close()
		return nil, err
	}
	if stored != "" && !strings.HasPrefix(stored, encPrefix) {
		plain, err := db.decryptSecret(stored)
		if err != nil {
			conn.Close()
			return nil, err
		}
		if err = db.SetSetting("discord_token", plain); err != nil {
			conn.Close()
			return nil, err
		}
	}
	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS studio_drafts (
		scope TEXT PRIMARY KEY,
		document TEXT NOT NULL,
		revision INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS guilds (
		guild_id TEXT PRIMARY KEY,
		verify_role_id TEXT DEFAULT '',
		verify_channel_id TEXT DEFAULT '',
		bot_role_id TEXT DEFAULT '',
		temp_voice_hub_id TEXT DEFAULT '',
		temp_voice_category_id TEXT DEFAULT '',
		mod_log_channel_id TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS temp_channels (
		channel_id TEXT PRIMARY KEY,
		guild_id TEXT NOT NULL,
		owner_id TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS economy (
		user_id TEXT NOT NULL,
		guild_id TEXT NOT NULL,
		balance INTEGER DEFAULT 1000,
		last_daily DATETIME DEFAULT '1970-01-01 00:00:00',
		PRIMARY KEY (user_id, guild_id)
	);

	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS guild_modules (
		guild_id TEXT NOT NULL,
		module_key TEXT NOT NULL,
		enabled INTEGER NOT NULL DEFAULT 0,
		config TEXT NOT NULL DEFAULT '{}',
		revision INTEGER NOT NULL DEFAULT 1,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (guild_id, module_key)
	);

	CREATE TABLE IF NOT EXISTS ticket_panels (
		id TEXT PRIMARY KEY,
		guild_id TEXT NOT NULL,
		channel_id TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		button_text TEXT NOT NULL DEFAULT 'Ticket erstellen',
		category_id TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS moderation_cases (
		id TEXT PRIMARY KEY,
		guild_id TEXT NOT NULL,
		target_id TEXT NOT NULL,
		actor_id TEXT NOT NULL,
		action TEXT NOT NULL,
		reason TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS tickets (
		id TEXT PRIMARY KEY,
		guild_id TEXT NOT NULL,
		channel_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		subject TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'open',
		claimed_by TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		closed_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS ticket_transcripts (
		ticket_id TEXT PRIMARY KEY,
		guild_id TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		expires_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS ticket_counters (
		guild_id TEXT PRIMARY KEY,
		last_number INTEGER NOT NULL DEFAULT 0
	);
	`
	_, err := db.conn.Exec(schema)
	return err
}

func (db *DB) GetGuildConfig(guildID string) (*GuildConfig, error) {
	query := `SELECT guild_id, verify_role_id, verify_channel_id, bot_role_id, temp_voice_hub_id, temp_voice_category_id, mod_log_channel_id FROM guilds WHERE guild_id = ?`
	row := db.conn.QueryRow(query, guildID)

	var cfg GuildConfig
	err := row.Scan(&cfg.GuildID, &cfg.VerifyRoleID, &cfg.VerifyChannelID, &cfg.BotRoleID, &cfg.TempVoiceHubID, &cfg.TempVoiceCategoryID, &cfg.ModLogChannelID)
	if err == sql.ErrNoRows {
		return &GuildConfig{GuildID: guildID}, nil
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (db *DB) SaveGuildConfig(cfg *GuildConfig) error {
	query := `
	INSERT INTO guilds (guild_id, verify_role_id, verify_channel_id, bot_role_id, temp_voice_hub_id, temp_voice_category_id, mod_log_channel_id)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(guild_id) DO UPDATE SET
		verify_role_id = excluded.verify_role_id,
		verify_channel_id = excluded.verify_channel_id,
		bot_role_id = excluded.bot_role_id,
		temp_voice_hub_id = excluded.temp_voice_hub_id,
		temp_voice_category_id = excluded.temp_voice_category_id,
		mod_log_channel_id = excluded.mod_log_channel_id;
	`
	_, err := db.conn.Exec(query, cfg.GuildID, cfg.VerifyRoleID, cfg.VerifyChannelID, cfg.BotRoleID, cfg.TempVoiceHubID, cfg.TempVoiceCategoryID, cfg.ModLogChannelID)
	return err
}

func (db *DB) AddTempChannel(channelID, guildID, ownerID string) error {
	_, err := db.conn.Exec(`INSERT INTO temp_channels (channel_id, guild_id, owner_id) VALUES (?, ?, ?)`, channelID, guildID, ownerID)
	return err
}

func (db *DB) RemoveTempChannel(channelID string) error {
	_, err := db.conn.Exec(`DELETE FROM temp_channels WHERE channel_id = ?`, channelID)
	return err
}

func (db *DB) IsTempChannel(channelID string) (bool, error) {
	var count int
	err := db.conn.QueryRow(`SELECT COUNT(*) FROM temp_channels WHERE channel_id = ?`, channelID).Scan(&count)
	return count > 0, err
}

func (db *DB) GetBalance(userID, guildID string) (int64, error) {
	var bal int64
	err := db.conn.QueryRow(`SELECT balance FROM economy WHERE user_id = ? AND guild_id = ?`, userID, guildID).Scan(&bal)
	if err == sql.ErrNoRows {
		// New account bonus: 1000 credits
		_, _ = db.conn.Exec(`INSERT INTO economy (user_id, guild_id, balance) VALUES (?, ?, 1000)`, userID, guildID)
		return 1000, nil
	}
	return bal, err
}

func (db *DB) UpdateBalance(userID, guildID string, amount int64) (int64, error) {
	current, err := db.GetBalance(userID, guildID)
	if err != nil {
		return 0, err
	}
	newBal := current + amount
	if newBal < 0 {
		return current, fmt.Errorf("insufficient balance")
	}
	_, err = db.conn.Exec(`UPDATE economy SET balance = ? WHERE user_id = ? AND guild_id = ?`, newBal, userID, guildID)
	return newBal, err
}

func (db *DB) ClaimDaily(userID, guildID string, reward int64) (int64, bool, error) {
	var lastDailyStr string
	err := db.conn.QueryRow(`SELECT last_daily FROM economy WHERE user_id = ? AND guild_id = ?`, userID, guildID).Scan(&lastDailyStr)
	if err == sql.ErrNoRows {
		_, _ = db.conn.Exec(`INSERT INTO economy (user_id, guild_id, balance, last_daily) VALUES (?, ?, ?, CURRENT_TIMESTAMP)`, userID, guildID, 1000+reward)
		return 1000 + reward, true, nil
	}
	if err != nil {
		return 0, false, err
	}

	lastDaily, _ := time.Parse("2006-01-02 15:04:05", lastDailyStr)
	if time.Since(lastDaily) < 24*time.Hour {
		bal, _ := db.GetBalance(userID, guildID)
		return bal, false, nil
	}

	newBal, err := db.UpdateBalance(userID, guildID, reward)
	if err != nil {
		return 0, false, err
	}
	_, _ = db.conn.Exec(`UPDATE economy SET last_daily = CURRENT_TIMESTAMP WHERE user_id = ? AND guild_id = ?`, userID, guildID)
	return newBal, true, nil
}

func (db *DB) GetSetting(key string) (string, error) {
	var val string
	err := db.conn.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if key == "discord_token" {
		return db.decryptSecret(val)
	}
	return val, nil
}

func (db *DB) SetSetting(key, val string) error {
	storedVal := val
	if key == "discord_token" {
		encrypted, err := db.encryptSecret(val)
		if err != nil {
			return fmt.Errorf("token encryption failed: %w", err)
		}
		storedVal = encrypted
	}
	_, err := db.conn.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, storedVal)
	return err
}

// SaveCredentialsTx saves bot credentials atomically in a single transaction.
func (db *DB) SaveCredentialsTx(token, appID, status string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if token != "" {
		encToken, err := db.encryptSecret(token)
		if err != nil {
			return fmt.Errorf("token encryption failed: %w", err)
		}
		_, err = tx.Exec(`INSERT INTO settings (key, value) VALUES ('discord_token', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, encToken)
		if err != nil {
			return err
		}
	}
	if appID != "" {
		_, err = tx.Exec(`INSERT INTO settings (key, value) VALUES ('discord_app_id', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, appID)
		if err != nil {
			return err
		}
	}
	if status != "" {
		_, err = tx.Exec(`INSERT INTO settings (key, value) VALUES ('bot_status', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, status)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

type ModuleRecord struct {
	GuildID   string `json:"guild_id"`
	ModuleKey string `json:"module_key"`
	Enabled   bool   `json:"enabled"`
	Config    string `json:"config"`
	Revision  int64  `json:"revision"`
}

func (db *DB) GetModule(guildID, moduleKey string) (*ModuleRecord, error) {
	var m ModuleRecord
	var enabledInt int
	query := `SELECT guild_id, module_key, enabled, config, revision FROM guild_modules WHERE guild_id = ? AND module_key = ?`
	err := db.conn.QueryRow(query, guildID, moduleKey).Scan(&m.GuildID, &m.ModuleKey, &enabledInt, &m.Config, &m.Revision)
	if err == sql.ErrNoRows {
		return &ModuleRecord{GuildID: guildID, ModuleKey: moduleKey, Enabled: false, Config: "{}", Revision: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	m.Enabled = enabledInt == 1
	return &m, nil
}

func (db *DB) SetModule(guildID, moduleKey string, enabled bool, configJSON string) (int64, error) {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	query := `
	INSERT INTO guild_modules (guild_id, module_key, enabled, config, revision, updated_at)
	VALUES (?, ?, ?, ?, 1, CURRENT_TIMESTAMP)
	ON CONFLICT(guild_id, module_key) DO UPDATE SET
		enabled = excluded.enabled,
		config = excluded.config,
		revision = guild_modules.revision + 1,
		updated_at = CURRENT_TIMESTAMP;
	`
	_, err := db.conn.Exec(query, guildID, moduleKey, enabledInt, configJSON)
	if err != nil {
		return 0, err
	}
	var rev int64
	_ = db.conn.QueryRow(`SELECT revision FROM guild_modules WHERE guild_id = ? AND module_key = ?`, guildID, moduleKey).Scan(&rev)
	return rev, nil
}

func (db *DB) ListModules(guildID string) ([]ModuleRecord, error) {
	rows, err := db.conn.Query(`SELECT guild_id, module_key, enabled, config, revision FROM guild_modules WHERE guild_id = ?`, guildID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ModuleRecord
	for rows.Next() {
		var m ModuleRecord
		var enabledInt int
		if err := rows.Scan(&m.GuildID, &m.ModuleKey, &enabledInt, &m.Config, &m.Revision); err == nil {
			m.Enabled = enabledInt == 1
			list = append(list, m)
		}
	}
	return list, nil
}
