package bot

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/benzjeremy/novacord/internal/database"
	"github.com/bwmarrin/discordgo"
)

func hexColorToInt(hexStr string) int {
	hexStr = strings.TrimPrefix(hexStr, "#")
	if len(hexStr) != 6 {
		return 0x5865F2
	}
	val, err := strconv.ParseInt(hexStr, 16, 32)
	if err != nil {
		return 0x5865F2
	}
	return int(val)
}

func boolPtr(b bool) *bool {
	return &b
}

// DeployDraft executes a full reset and applies the StudioDraft 1:1 to the Discord server.
func (b *Bot) DeployDraft(guildID string, d *database.StudioDraft) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Session == nil {
		return fmt.Errorf("bot session is not connected")
	}
	if d == nil || !d.Valid() {
		return fmt.Errorf("ungültiger oder leerer Studio-Entwurf")
	}
	if len(d.Categories) == 0 {
		return fmt.Errorf("der Entwurf enthält keine Kategorien; ein leerer Server wird nicht bereitgestellt")
	}

	guild, err := b.Session.Guild(guildID)
	if err != nil {
		return fmt.Errorf("discord server nicht gefunden: %w", err)
	}
	if b.Session.State.User == nil {
		return fmt.Errorf("bot identity unavailable")
	}
	member, err := b.Session.GuildMember(guildID, b.Session.State.User.ID)
	if err != nil {
		return fmt.Errorf("bot permissions could not be checked: %w", err)
	}
	permissions := int64(0)
	position := 0
	for _, role := range guild.Roles {
		matched := role.ID == guildID
		for _, id := range member.Roles {
			if role.ID == id {
				matched = true
			}
		}
		if matched {
			permissions |= role.Permissions
			if role.Position > position {
				position = role.Position
			}
		}
	}
	needed := int64(discordgo.PermissionManageChannels | discordgo.PermissionManageRoles)
	if permissions&discordgo.PermissionAdministrator == 0 && permissions&needed != needed {
		return fmt.Errorf("der Bot benötigt Rollen verwalten und Kanäle verwalten")
	}
	if position == 0 {
		return fmt.Errorf("die Bot-Rolle muss über @everyone stehen")
	}
	if len(guild.Roles)+len(d.Roles)+2 > 250 {
		return fmt.Errorf("das Rollenlimit des Servers würde überschritten")
	}

	log.Printf("[Novacord Deploy] Starte Full-Reset & Setup für Guild '%s' (%s) mit Entwurf '%s'...", guild.Name, guildID, d.Name)

	// 1. Full Reset: Alle bisherigen Channels und Kategorien der Guild löschen
	existingChannels, err := b.Session.GuildChannels(guildID)
	if err != nil {
		return fmt.Errorf("kanäle konnten nicht abgerufen werden: %w", err)
	}

	for _, ch := range existingChannels {
		if _, err := b.Session.ChannelDelete(ch.ID); err != nil {
			return fmt.Errorf("server reset stopped after a channel deletion failed; changes may be partial: %w", err)
		}
	}

	// 2. Rollen anlegen
	// System-Rolle: Bot
	botRole, err := b.Session.GuildRoleCreate(guildID, &discordgo.RoleParams{
		Name:        "Bot",
		Color:       intPtr(0x5865F2),
		Mentionable: boolPtr(false),
	})
	if err != nil {
		return fmt.Errorf("bot role creation failed after reset: %w", err)
	}
	if err = b.Session.GuildMemberRoleAdd(guildID, b.Session.State.User.ID, botRole.ID); err != nil {
		return fmt.Errorf("bot role assignment failed: %w", err)
	}

	// Rollen-Mapping: draftRoleID -> Discord Snowflake ID
	draftRoleMap := make(map[string]string)
	var memberRoleID string

	for _, r := range d.Roles {
		createdRole, err := b.Session.GuildRoleCreate(guildID, &discordgo.RoleParams{
			Name:        r.Name,
			Color:       intPtr(hexColorToInt(r.Color)),
			Mentionable: boolPtr(false),
		})
		if err != nil {
			return fmt.Errorf("role %q could not be created; deployment is partial: %w", r.Name, err)
		}
		draftRoleMap[r.ID] = createdRole.ID

		if memberRoleID == "" && (strings.EqualFold(r.Name, "member") || strings.EqualFold(r.Name, "mitglied")) {
			memberRoleID = createdRole.ID
		}
	}

	// Falls keine Rolle "Member"/"Mitglied" hieß, System-Member-Rolle anlegen
	if memberRoleID == "" {
		mRole, err := b.Session.GuildRoleCreate(guildID, &discordgo.RoleParams{
			Name:        "Member",
			Color:       intPtr(0x2ECC71),
			Mentionable: boolPtr(false),
		})
		if err != nil {
			return fmt.Errorf("member role creation failed: %w", err)
		}
		memberRoleID = mRole.ID
	}

	botRoleID := ""
	if botRole != nil {
		botRoleID = botRole.ID
	}

	cfg := database.GuildConfig{
		GuildID:      guildID,
		VerifyRoleID: memberRoleID,
		BotRoleID:    botRoleID,
	}

	// 3. Kategorien und Kanäle erstellen
	for _, cat := range d.Categories {
		createdCat, err := b.Session.GuildChannelCreateComplex(guildID, discordgo.GuildChannelCreateData{
			Name: cat.Name,
			Type: discordgo.ChannelTypeGuildCategory,
		})
		if err != nil {
			return fmt.Errorf("category %q could not be created; deployment is partial: %w", cat.Name, err)
		}

		for _, ch := range cat.Channels {
			chType := discordgo.ChannelTypeGuildText
			if ch.Type == "voice" {
				chType = discordgo.ChannelTypeGuildVoice
			}

			// Berechtigungen aufbauen:
			// Standardmäßig hat @everyone KEINEN Zugriff (ViewChannel Denied)
			var overwrites []*discordgo.PermissionOverwrite

			isVerifyChannel := strings.Contains(strings.ToLower(ch.Name), "verify") || strings.Contains(strings.ToLower(ch.Name), "verifiz")
			isInfoChannel := strings.Contains(strings.ToLower(ch.Name), "rules") || strings.Contains(strings.ToLower(ch.Name), "regeln") ||
				strings.Contains(strings.ToLower(ch.Name), "announcements") || strings.Contains(strings.ToLower(ch.Name), "ankündigungen")

			if isVerifyChannel {
				// @everyone darf verify sehen, aber nicht schreiben
				overwrites = append(overwrites, &discordgo.PermissionOverwrite{
					ID:    guildID, // @everyone role ID ist gleich guildID
					Type:  discordgo.PermissionOverwriteTypeRole,
					Allow: discordgo.PermissionViewChannel | discordgo.PermissionReadMessageHistory,
					Deny:  discordgo.PermissionSendMessages | discordgo.PermissionAddReactions,
				})
			} else if isInfoChannel {
				// @everyone darf Regeln/Ankündigungen lesen
				overwrites = append(overwrites, &discordgo.PermissionOverwrite{
					ID:    guildID,
					Type:  discordgo.PermissionOverwriteTypeRole,
					Allow: discordgo.PermissionViewChannel | discordgo.PermissionReadMessageHistory,
					Deny:  discordgo.PermissionSendMessages,
				})
			} else {
				// Alle anderen Kanäle: @everyone sieht nichts
				overwrites = append(overwrites, &discordgo.PermissionOverwrite{
					ID:   guildID,
					Type: discordgo.PermissionOverwriteTypeRole,
					Deny: discordgo.PermissionViewChannel,
				})
			}

			// Zugriff für verifizierte Mitglieder (Member Rolle)
			if len(ch.RoleIDs) == 0 && memberRoleID != "" && !isVerifyChannel {
				if chType == discordgo.ChannelTypeGuildText {
					overwrites = append(overwrites, &discordgo.PermissionOverwrite{
						ID:    memberRoleID,
						Type:  discordgo.PermissionOverwriteTypeRole,
						Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionReadMessageHistory | discordgo.PermissionAttachFiles | discordgo.PermissionEmbedLinks,
					})
				} else {
					overwrites = append(overwrites, &discordgo.PermissionOverwrite{
						ID:    memberRoleID,
						Type:  discordgo.PermissionOverwriteTypeRole,
						Allow: discordgo.PermissionViewChannel | discordgo.PermissionVoiceConnect | discordgo.PermissionVoiceSpeak,
					})
				}
			}

			// Spezifische Rollen-Zugriffe aus dem Entwurf
			for _, rID := range ch.RoleIDs {
				discordRoleID := draftRoleMap[rID]
				if discordRoleID != "" {
					if chType == discordgo.ChannelTypeGuildText {
						overwrites = append(overwrites, &discordgo.PermissionOverwrite{
							ID:    discordRoleID,
							Type:  discordgo.PermissionOverwriteTypeRole,
							Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionReadMessageHistory | discordgo.PermissionAttachFiles | discordgo.PermissionEmbedLinks,
						})
					} else {
						overwrites = append(overwrites, &discordgo.PermissionOverwrite{
							ID:    discordRoleID,
							Type:  discordgo.PermissionOverwriteTypeRole,
							Allow: discordgo.PermissionViewChannel | discordgo.PermissionVoiceConnect | discordgo.PermissionVoiceSpeak,
						})
					}
				}
			}

			createdCh, err := b.Session.GuildChannelCreateComplex(guildID, discordgo.GuildChannelCreateData{
				Name:                 ch.Name,
				Type:                 chType,
				ParentID:             createdCat.ID,
				PermissionOverwrites: overwrites,
			})
			if err != nil {
				return fmt.Errorf("channel %q could not be created; deployment is partial: %w", ch.Name, err)
			}

			// Spezielle Funktionskanäle erkennen
			if isVerifyChannel {
				cfg.VerifyChannelID = createdCh.ID
				if err := b.sendVerifyPanel(createdCh.ID); err != nil {
					return fmt.Errorf("verification panel could not be published: %w", err)
				}
			}

			if strings.Contains(strings.ToLower(ch.Name), "ticket") || strings.Contains(strings.ToLower(ch.Name), "support") {
				if err := b.sendTicketPanel(createdCh.ID); err != nil {
					return fmt.Errorf("ticket panel could not be published: %w", err)
				}
			}

			if chType == discordgo.ChannelTypeGuildVoice && strings.Contains(strings.ToLower(ch.Name), "join to create") {
				cfg.TempVoiceHubID = createdCh.ID
				cfg.TempVoiceCategoryID = createdCat.ID
			}

			if strings.Contains(strings.ToLower(ch.Name), "mod-log") || strings.Contains(strings.ToLower(ch.Name), "audit") {
				cfg.ModLogChannelID = createdCh.ID
			}

		}
	}

	// 4. Konfiguration speichern
	if err := b.DB.SaveGuildConfig(&cfg); err != nil {
		return fmt.Errorf("discord changes were applied but configuration could not be saved: %w", err)
	}

	log.Printf("[Novacord Deploy] Setup für Guild '%s' erfolgreich abgeschlossen!", guild.Name)
	return nil
}

func (b *Bot) sendVerifyPanel(channelID string) error {
	embed := &discordgo.MessageEmbed{
		Title:       "🛡️ Server-Verifizierung",
		Description: "Willkommen auf dem Server!\n\nUm Spam und Bots fernzuhalten, klicke bitte unten auf **Verifizieren** und löse ein kurzes Sicherheits-Captcha.",
		Color:       0x5865F2,
		Footer: &discordgo.MessageEmbedFooter{
			Text: "NovaCord Security Shield",
		},
	}

	button := discordgo.Button{
		Label:    "✅ Verifizieren",
		Style:    discordgo.SuccessButton,
		CustomID: "verify_button",
	}

	_, err := b.Session.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
		Embeds:     []*discordgo.MessageEmbed{embed},
		Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{button}}},
	})
	return err
}

func (b *Bot) sendTicketPanel(channelID string) error {
	embed := &discordgo.MessageEmbed{
		Title:       "🎫 Support & Hilfe",
		Description: "Benötigst du Hilfe oder möchtest eine Anfrage an das Moderationsteam stellen?\n\nKlicke unten auf den Button, um ein privates Support-Ticket zu öffnen.",
		Color:       0x9687F4,
		Footer: &discordgo.MessageEmbedFooter{
			Text: "NovaCord Ticket System",
		},
	}

	button := discordgo.Button{
		Label:    "📩 Ticket erstellen",
		Style:    discordgo.PrimaryButton,
		CustomID: "ticket_create_btn",
	}

	_, err := b.Session.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
		Embeds:     []*discordgo.MessageEmbed{embed},
		Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{button}}},
	})
	return err
}
