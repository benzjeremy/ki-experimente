package bot

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) handleVerifyButtonClick(s *discordgo.Session, i *discordgo.InteractionCreate) {
	n1 := rand.Intn(9) + 1
	n2 := rand.Intn(9) + 1
	expected := n1 + n2

	modal := discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: fmt.Sprintf("modal_verify:%d", expected),
			Title:    "Verifizierung – Spamschutz",
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{
					Components: []discordgo.MessageComponent{
						discordgo.TextInput{
							CustomID:    "verify_answer",
							Label:       fmt.Sprintf("Sicherheitsfrage: Was ist %d + %d?", n1, n2),
							Style:       discordgo.TextInputShort,
							Placeholder: "Gib das Ergebnis als Zahl ein",
							Required:    true,
							MaxLength:   4,
						},
					},
				},
			},
		},
	}

	_ = s.InteractionRespond(i.Interaction, &modal)
}

func (b *Bot) handleVerifyModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ModalSubmitData()
	parts := strings.Split(data.CustomID, ":")
	if len(parts) != 2 {
		return
	}
	expected := parts[1]

	var answer string
	for _, row := range data.Components {
		if actionRow, ok := row.(*discordgo.ActionsRow); ok {
			for _, comp := range actionRow.Components {
				if input, ok := comp.(*discordgo.TextInput); ok && input.CustomID == "verify_answer" {
					answer = strings.TrimSpace(input.Value)
				}
			}
		}
	}

	if answer != expected {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Das Ergebnis war leider falsch. Bitte klicke erneut auf **Verifizieren** und probiere es noch einmal.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	// Ergebnis korrekt -> Member Rolle zuweisen
	cfg, err := b.DB.GetGuildConfig(i.GuildID)
	if err != nil || cfg.VerifyRoleID == "" {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "⚠️ Die Verifizierungs-Rolle ist noch nicht konfiguriert. Bitte `/einrichten` ausführen.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	err = s.GuildMemberRoleAdd(i.GuildID, i.Member.User.ID, cfg.VerifyRoleID)
	if err != nil {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("❌ Fehler beim Zuweisen der Rolle: %v (Prüfe die Bot-Rechte)", err),
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "✅ Du wurdest erfolgreich verifiziert! Willkommen auf dem Server 🎉",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
