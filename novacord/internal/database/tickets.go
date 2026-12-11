package database

import (
	"database/sql"
	"time"
)

type TicketRecord struct {
	ID        string    `json:"id"`
	GuildID   string    `json:"guild_id"`
	ChannelID string    `json:"channel_id"`
	UserID    string    `json:"user_id"`
	Subject   string    `json:"subject"`
	Status    string    `json:"status"` // open, claimed, closed
	ClaimedBy string    `json:"claimed_by"`
	CreatedAt time.Time `json:"created_at"`
	ClosedAt  *time.Time `json:"closed_at,omitempty"`
}

// GetNextTicketNumber returns the next incrementing ticket number for a guild.
func (db *DB) GetNextTicketNumber(guildID string) (int, error) {
	tx, err := db.conn.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`CREATE TABLE IF NOT EXISTS ticket_counters (guild_id TEXT PRIMARY KEY, last_number INTEGER NOT NULL DEFAULT 0)`)
	if err != nil {
		return 0, err
	}

	var current int
	err = tx.QueryRow(`SELECT last_number FROM ticket_counters WHERE guild_id = ?`, guildID).Scan(&current)
	if err == sql.ErrNoRows {
		current = 0
		_, err = tx.Exec(`INSERT INTO ticket_counters (guild_id, last_number) VALUES (?, 1)`, guildID)
		if err != nil {
			return 0, err
		}
		return 1, tx.Commit()
	} else if err != nil {
		return 0, err
	}

	next := current + 1
	_, err = tx.Exec(`UPDATE ticket_counters SET last_number = ? WHERE guild_id = ?`, next, guildID)
	if err != nil {
		return 0, err
	}

	return next, tx.Commit()
}

// CreateTicket records a newly opened ticket.
func (db *DB) CreateTicket(id, guildID, channelID, userID, subject string) error {
	query := `INSERT INTO tickets (id, guild_id, channel_id, user_id, subject, status, claimed_by, created_at)
	VALUES (?, ?, ?, ?, ?, 'open', '', CURRENT_TIMESTAMP)`
	_, err := db.conn.Exec(query, id, guildID, channelID, userID, subject)
	return err
}

// GetTicketByChannel finds a ticket by its Discord channel ID.
func (db *DB) GetTicketByChannel(channelID string) (*TicketRecord, error) {
	query := `SELECT id, guild_id, channel_id, user_id, subject, status, claimed_by, created_at, closed_at FROM tickets WHERE channel_id = ?`
	row := db.conn.QueryRow(query, channelID)

	var t TicketRecord
	var closedAt sql.NullTime
	err := row.Scan(&t.ID, &t.GuildID, &t.ChannelID, &t.UserID, &t.Subject, &t.Status, &t.ClaimedBy, &t.CreatedAt, &closedAt)
	if err != nil {
		return nil, err
	}
	if closedAt.Valid {
		t.ClosedAt = &closedAt.Time
	}
	return &t, nil
}

// ClaimTicket marks a ticket as claimed by a moderator.
func (db *DB) ClaimTicket(channelID, moderatorID string) error {
	_, err := db.conn.Exec(`UPDATE tickets SET status = 'claimed', claimed_by = ? WHERE channel_id = ?`, moderatorID, channelID)
	return err
}

// CloseTicket marks a ticket as closed.
func (db *DB) CloseTicket(channelID string) error {
	_, err := db.conn.Exec(`UPDATE tickets SET status = 'closed', closed_at = CURRENT_TIMESTAMP WHERE channel_id = ?`, channelID)
	return err
}

// ReopenTicket marks a ticket as open again.
func (db *DB) ReopenTicket(channelID string) error {
	_, err := db.conn.Exec(`UPDATE tickets SET status = 'open', closed_at = NULL WHERE channel_id = ?`, channelID)
	return err
}

// SaveTicketTranscript stores the transcript for exactly 24 hours (privacy requirement).
func (db *DB) SaveTicketTranscript(ticketID, guildID, content string) error {
	query := `INSERT INTO ticket_transcripts (ticket_id, guild_id, content, created_at, expires_at)
	VALUES (?, ?, ?, CURRENT_TIMESTAMP, datetime(CURRENT_TIMESTAMP, '+24 hours'))
	ON CONFLICT(ticket_id) DO UPDATE SET content = excluded.content, expires_at = excluded.expires_at`
	_, err := db.conn.Exec(query, ticketID, guildID, content)
	return err
}

// GetTicketTranscript returns the transcript if not expired.
func (db *DB) GetTicketTranscript(ticketID string) (string, error) {
	var content string
	query := `SELECT content FROM ticket_transcripts WHERE ticket_id = ? AND expires_at > CURRENT_TIMESTAMP`
	err := db.conn.QueryRow(query, ticketID).Scan(&content)
	if err != nil {
		return "", err
	}
	return content, nil
}

// CleanupExpiredTranscripts permanently removes transcripts older than 24h.
func (db *DB) CleanupExpiredTranscripts() (int64, error) {
	res, err := db.conn.Exec(`DELETE FROM ticket_transcripts WHERE expires_at <= CURRENT_TIMESTAMP`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
