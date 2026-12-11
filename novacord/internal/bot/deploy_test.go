package bot

import (
	"testing"

	"github.com/benzjeremy/novacord/internal/database"
)

func TestHexColorToInt(t *testing.T) {
	tests := []struct {
		hex  string
		want int
	}{
		{"#5865F2", 0x5865F2},
		{"5865F2", 0x5865F2},
		{"#FFFFFF", 0xFFFFFF},
		{"#000000", 0x000000},
		{"invalid", 0x5865F2},
		{"#123", 0x5865F2},
	}

	for _, tt := range tests {
		got := hexColorToInt(tt.hex)
		if got != tt.want {
			t.Errorf("hexColorToInt(%q) = %x, want %x", tt.hex, got, tt.want)
		}
	}
}

func TestDeployDraftValidation(t *testing.T) {
	b := &Bot{}

	// 1. Nil draft
	err := b.DeployDraft("12345", nil)
	if err == nil {
		t.Error("expected error for nil draft, got nil")
	}

	// 2. Invalid draft (empty name)
	d := &database.StudioDraft{
		Version: 1,
		Name:    "",
	}
	err = b.DeployDraft("12345", d)
	if err == nil {
		t.Error("expected error for invalid draft, got nil")
	}

	// 3. Valid draft but nil session
	validDraft := &database.StudioDraft{
		Version: 1,
		Name:    "Community Server",
	}
	validDraft.Normalize()
	err = b.DeployDraft("12345", validDraft)
	if err == nil {
		t.Error("expected error when bot session is nil, got nil")
	}
}
