package bot

import (
	"bytes"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) handleTicketCreateButtonClick(s *discordgo.Session, i *discordgo.InteractionCreate) {
	modal := discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: "modal_ticket_create",
			Title:    "Support-Ticket erstellen",
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{
					Components: []discordgo.MessageComponent{
						discordgo.TextInput{
							CustomID:    "ticket_subject",
							Label:       "Thema / Betreff",
							Style:       discordgo.TextInputShort,
							Placeholder: "z.B. Frage zur Freischaltung, Hilfe bei Bot",
							Required:    true,
							MaxLength:   100,
						},
					},
				},
				discordgo.ActionsRow{
					Components: []discordgo.MessageComponent{
						discordgo.TextInput{
							CustomID:    "ticket_description",
							Label:       "Beschreibung deines Anliegens",
							Style:       discordgo.TextInputParagraph,
							Placeholder: "Beschreibe hier dein Anliegen möglichst genau...",
							Required:    true,
							MaxLength:   1000,
						},
					},
				},
			},
		},
	}

	_ = s.InteractionRespond(i.Interaction, &modal)
}

func (b *Bot) handleTicketModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ModalSubmitData()
	var subject, desc string

	for _, row := range data.Components {
		if actionRow, ok := row.(*discordgo.ActionsRow); ok {
			for _, comp := range actionRow.Components {
				if input, ok := comp.(*discordgo.TextInput); ok {
					switch input.CustomID {
					case "ticket_subject":
						subject = strings.TrimSpace(input.Value)
					case "ticket_description":
						desc = strings.TrimSpace(input.Value)
					}
				}
			}
		}
	}

	// Defer response
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsEphemeral,
		},
	})

	guildID := i.GuildID
	num, err := b.DB.GetNextTicketNumber(guildID)
	if err != nil {
		num = int(time.Now().Unix() % 10000)
	}
	channelName := fmt.Sprintf("ticket-%04d", num)

	// Suche oder erstelle Tickets-Kategorie
	channels, _ := s.GuildChannels(guildID)
	var ticketCatID string
	for _, ch := range channels {
		if ch.Type == discordgo.ChannelTypeGuildCategory && (strings.EqualFold(ch.Name, "tickets") || strings.EqualFold(ch.Name, "support")) {
			ticketCatID = ch.ID
			break
		}
	}

	if ticketCatID == "" {
		newCat, err := s.GuildChannelCreateComplex(guildID, discordgo.GuildChannelCreateData{
			Name: "🎫 TICKETS",
			Type: discordgo.ChannelTypeGuildCategory,
		})
		if err == nil && newCat != nil {
			ticketCatID = newCat.ID
		}
	}

	// Permissions: @everyone verweigern, User + Bot erlauben
	overwrites := []*discordgo.PermissionOverwrite{
		{
			ID:   guildID,
			Type: discordgo.PermissionOverwriteTypeRole,
			Deny: discordgo.PermissionViewChannel,
		},
		{
			ID:    i.Member.User.ID,
			Type:  discordgo.PermissionOverwriteTypeMember,
			Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionReadMessageHistory | discordgo.PermissionAttachFiles | discordgo.PermissionEmbedLinks,
		},
	}

	if s.State.User != nil {
		overwrites = append(overwrites, &discordgo.PermissionOverwrite{
			ID:    s.State.User.ID,
			Type:  discordgo.PermissionOverwriteTypeMember,
			Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionManageChannels | discordgo.PermissionReadMessageHistory,
		})
	}

	// Finde Moderator/Admin-Rollen und gib ihnen Zugriff
	for _, role := range i.Member.Roles {
		overwrites = append(overwrites, &discordgo.PermissionOverwrite{
			ID:    role,
			Type:  discordgo.PermissionOverwriteTypeRole,
			Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionReadMessageHistory | discordgo.PermissionAttachFiles,
		})
		break
	}

	newCh, err := s.GuildChannelCreateComplex(guildID, discordgo.GuildChannelCreateData{
		Name:                 channelName,
		Type:                 discordgo.ChannelTypeGuildText,
		ParentID:             ticketCatID,
		PermissionOverwrites: overwrites,
	})
	if err != nil {
		log.Printf("[Novacord Ticket] Fehler beim Erstellen des Kanals: %v", err)
		_, _ = s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
			Content: fmt.Sprintf("❌ Fehler beim Erstellen des Tickets: %v", err),
		})
		return
	}

	ticketID := fmt.Sprintf("t-%s-%04d", guildID, num)
	_ = b.DB.CreateTicket(ticketID, guildID, newCh.ID, i.Member.User.ID, subject)

	// Willkommens-Embed im Ticket-Kanal senden
	embed := &discordgo.MessageEmbed{
		Title:       fmt.Sprintf("🎫 Ticket #%04d: %s", num, subject),
		Description: fmt.Sprintf("**Ersteller:** <@%s>\n\n**Anliegen:**\n%s\n\nEin Teammitglied wird sich in Kürze bei dir melden. Über die folgenden Buttons kannst du das Ticket verwalten.", i.Member.User.ID, desc),
		Color:       0x9687F4,
		Timestamp:   time.Now().Format(time.RFC3339),
		Footer: &discordgo.MessageEmbedFooter{
			Text: "NovaCord Support System · Transkripte werden 24h gespeichert",
		},
	}

	buttons := discordgo.ActionsRow{
		Components: []discordgo.MessageComponent{
			discordgo.Button{
				Label:    "🔒 Ticket schließen",
				Style:    discordgo.DangerButton,
				CustomID: "ticket_close",
			},
			discordgo.Button{
				Label:    "📜 Transkript speichern",
				Style:    discordgo.SecondaryButton,
				CustomID: "ticket_transcript",
			},
			discordgo.Button{
				Label:    "👤 Ticket übernehmen",
				Style:    discordgo.SuccessButton,
				CustomID: "ticket_claim",
			},
		},
	}

	_, _ = s.ChannelMessageSendComplex(newCh.ID, &discordgo.MessageSend{
		Content:    fmt.Sprintf("<@%s> Dein Support-Ticket wurde geöffnet.", i.Member.User.ID),
		Embeds:     []*discordgo.MessageEmbed{embed},
		Components: []discordgo.MessageComponent{buttons},
	})

	_, _ = s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
		Content: fmt.Sprintf("✅ Dein Ticket wurde erfolgreich erstellt: <#%s>", newCh.ID),
	})
}

func (b *Bot) handleTicketClaim(s *discordgo.Session, i *discordgo.InteractionCreate) {
	// Prüfe Berechtigung (nur Mods/Admins)
	if i.Member.Permissions&discordgo.PermissionManageMessages == 0 && i.Member.Permissions&discordgo.PermissionAdministrator == 0 {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "⛔ Nur Moderatoren und Administratoren können Tickets übernehmen.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	_ = b.DB.ClaimTicket(i.ChannelID, i.Member.User.ID)

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("👤 <@%s> hat dieses Ticket übernommen und betreut es nun.", i.Member.User.ID),
		},
	})
}

func (b *Bot) handleTicketTranscript(s *discordgo.Session, i *discordgo.InteractionCreate) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsEphemeral,
		},
	})

	content := b.buildTranscriptText(s, i.ChannelID)
	ticket, _ := b.DB.GetTicketByChannel(i.ChannelID)
	ticketID := i.ChannelID
	if ticket != nil {
		ticketID = ticket.ID
	}

	_ = b.DB.SaveTicketTranscript(ticketID, i.GuildID, content)

	file := &discordgo.File{
		Name:        fmt.Sprintf("transcript-%s.txt", i.ChannelID),
		ContentType: "text/plain; charset=utf-8",
		Reader:      bytes.NewReader([]byte(content)),
	}

	_, _ = s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
		Content: "📜 Hier ist dein Transkript (aus Datenschutzgründen 24h lokal gespeichert):",
		Files:   []*discordgo.File{file},
	})
}

func (b *Bot) handleTicketClosePrompt(s *discordgo.Session, i *discordgo.InteractionCreate) {
	embed := &discordgo.MessageEmbed{
		Title:       "🔒 Ticket schließen bestätigen",
		Description: "Möchtest du dieses Ticket wirklich schließen?\n\nBeim Schließen wird ein Transkript erstellt, per Direktnachricht an den Ersteller gesendet und der Kanal gelöscht.",
		Color:       0xED4245,
	}

	buttons := discordgo.ActionsRow{
		Components: []discordgo.MessageComponent{
			discordgo.Button{
				Label:    "✅ Endgültig schließen",
				Style:    discordgo.DangerButton,
				CustomID: "ticket_close_confirm",
			},
			discordgo.Button{
				Label:    "❌ Abbrechen",
				Style:    discordgo.SecondaryButton,
				CustomID: "ticket_close_cancel",
			},
		},
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds:     []*discordgo.MessageEmbed{embed},
			Components: []discordgo.MessageComponent{buttons},
		},
	})
}

func (b *Bot) handleTicketCloseCancel(s *discordgo.Session, i *discordgo.InteractionCreate) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{
			Content:    "Schließen abgebrochen. Das Ticket bleibt geöffnet.",
			Embeds:     []*discordgo.MessageEmbed{},
			Components: []discordgo.MessageComponent{},
		},
	})
}

func (b *Bot) handleTicketCloseConfirm(s *discordgo.Session, i *discordgo.InteractionCreate) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "🔒 Ticket wird geschlossen und Transkript erstellt …",
		},
	})

	transcript := b.buildTranscriptText(s, i.ChannelID)
	ticket, _ := b.DB.GetTicketByChannel(i.ChannelID)
	ticketID := i.ChannelID
	var userID string
	if ticket != nil {
		ticketID = ticket.ID
		userID = ticket.UserID
	}

	_ = b.DB.SaveTicketTranscript(ticketID, i.GuildID, transcript)
	_ = b.DB.CloseTicket(i.ChannelID)

	// DM an Ersteller senden
	if userID != "" {
		dmChannel, err := s.UserChannelCreate(userID)
		if err == nil && dmChannel != nil {
			file := &discordgo.File{
				Name:        "ticket-transkript.txt",
				ContentType: "text/plain; charset=utf-8",
				Reader:      bytes.NewReader([]byte(transcript)),
			}
			_, _ = s.ChannelMessageSendComplex(dmChannel.ID, &discordgo.MessageSend{
				Content: fmt.Sprintf("Hallo! Dein Support-Ticket auf dem Server wurde geschlossen. Hier ist dein Transkript (aus Datenschutzgründen 24h verfügbar):"),
				Files:   []*discordgo.File{file},
			})
		}
	}

	// Falls ModLog konfiguriert ist, Log-Eintrag senden
	cfg, err := b.DB.GetGuildConfig(i.GuildID)
	if err == nil && cfg.ModLogChannelID != "" {
		embed := &discordgo.MessageEmbed{
			Title:       fmt.Sprintf("📋 Ticket geschlossen: %s", ticketID),
			Description: fmt.Sprintf("Geschlossen durch: <@%s>\nErsteller: <@%s>", i.Member.User.ID, userID),
			Color:       0xED4245,
			Timestamp:   time.Now().Format(time.RFC3339),
		}
		_, _ = s.ChannelMessageSendEmbed(cfg.ModLogChannelID, embed)
	}

	// Nach kurzer Pause Kanal löschen
	go func(chID string) {
		time.Sleep(3 * time.Second)
		_, _ = s.ChannelDelete(chID)
	}(i.ChannelID)
}

func (b *Bot) buildTranscriptText(s *discordgo.Session, channelID string) string {
	msgs, err := s.ChannelMessages(channelID, 100, "", "", "")
	if err != nil || len(msgs) == 0 {
		return "Keine Nachrichten im Ticket gefunden."
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("=== NOVACORD SUPPORT TRANSKRIPT ===\n"))
	sb.WriteString(fmt.Sprintf("Kanal-ID: %s\n", channelID))
	sb.WriteString(fmt.Sprintf("Exportiert am: %s\n", time.Now().Format(time.RFC1123)))
	sb.WriteString("--------------------------------------------------\n\n")

	// Discord liefert Nachrichten von neu nach alt -> umkehren
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]
		ts := m.Timestamp
		author := "Unbekannt"
		if m.Author != nil {
			author = m.Author.Username
		}
		sb.WriteString(fmt.Sprintf("[%s] %s: %s\n", ts.Format("2006-01-02 15:04:05"), author, m.Content))
	}

	return sb.String()
}
