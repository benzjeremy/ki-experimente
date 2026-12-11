package bot

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/benzjeremy/novacord/internal/database"
	"github.com/bwmarrin/discordgo"
)

type Config struct {
	Token    string
	AppID    string
	DBPath   string
	HTTPPort string
}

type Bot struct {
	Session *discordgo.Session
	DB      *database.DB
	Config  Config

	mu     sync.RWMutex
	online atomic.Bool
}

func New(cfg Config, db *database.DB) (*Bot, error) {
	dg, err := discordgo.New("Bot " + cfg.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to create discord session: %w", err)
	}

	b := &Bot{
		Session: dg,
		DB:      db,
		Config:  cfg,
	}

	// Required intents
	dg.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsGuildVoiceStates |
		discordgo.IntentsGuildMembers |
		discordgo.IntentsMessageContent

	dg.AddHandler(b.onReady)
	dg.AddHandler(b.onInteraction)
	dg.AddHandler(b.onVoiceStateUpdate)
	dg.AddHandler(b.onGuildMemberAdd)
	dg.AddHandler(func(_ *discordgo.Session, _ *discordgo.Disconnect) { b.online.Store(false) })

	return b, nil
}

func (b *Bot) Start() error {
	if err := b.Session.Open(); err != nil {
		return fmt.Errorf("error opening discord gateway connection: %w", err)
	}
	return nil
}

func (b *Bot) Close() error {
	b.online.Store(false)
	return b.Session.Close()
}

func (b *Bot) Online() bool { return b != nil && b.online.Load() }

func (b *Bot) onReady(s *discordgo.Session, r *discordgo.Ready) {
	b.online.Store(true)
	log.Printf("[Novacord] Logged in as %s#%s (%s)", r.User.Username, r.User.Discriminator, r.User.ID)
	_ = s.UpdateGameStatus(0, "🛡️ /einrichten | Novacord v1.0")

	// Register Application Commands globally
	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "einrichten",
			Description: "Ersetzt alle Serverkanäle durch den gespeicherten Studio-Entwurf",
			Options:     []*discordgo.ApplicationCommandOption{{Type: discordgo.ApplicationCommandOptionString, Name: "bestaetigung", Description: "Exakten Servernamen eingeben: bestehende Kanäle und Nachrichten werden gelöscht", Required: true}},
		},
		{
			Name:        "daily",
			Description: "Hole dir deine tägliche Belohnung von 500 Credits ab",
		},
		{
			Name:        "balance",
			Description: "Zeigt dein aktuelles Casino- & Server-Guthaben an",
		},
		{
			Name:        "coinflip",
			Description: "Setze Credits auf Kopf oder Zahl",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "wahl",
					Description: "Kopf oder Zahl",
					Required:    true,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Kopf", Value: "kopf"},
						{Name: "Zahl", Value: "zahl"},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "einsatz",
					Description: "Einsatz in Credits",
					Required:    true,
				},
			},
		},
		{
			Name:        "slots",
			Description: "Spiele an der Slot-Maschine",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "einsatz",
					Description: "Einsatz in Credits",
					Required:    true,
				},
			},
		},
		{
			Name:        "dice",
			Description: "Würfle gegen das Haus (1-6)",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "einsatz",
					Description: "Einsatz in Credits",
					Required:    true,
				},
			},
		},
		{
			Name:        "clear",
			Description: "Löscht eine bestimmte Anzahl von Nachrichten",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "anzahl",
					Description: "Anzahl der Nachrichten (1-100)",
					Required:    true,
				},
			},
		},
	}

	for _, cmd := range commands {
		_, err := s.ApplicationCommandCreate(s.State.User.ID, "", cmd)
		if err != nil {
			log.Printf("[Novacord] Failed to register slash command %s: %v", cmd.Name, err)
		}
	}
	log.Printf("[Novacord] Slash commands registered successfully.")
}

func (b *Bot) onInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		b.handleSlashCommand(s, i)
	case discordgo.InteractionMessageComponent:
		b.handleComponent(s, i)
	case discordgo.InteractionModalSubmit:
		b.handleModalSubmit(s, i)
	}
}

func (b *Bot) handleSlashCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ApplicationCommandData()
	switch data.Name {
	case "einrichten":
		b.handleEinrichten(s, i)
	case "daily":
		b.handleDaily(s, i)
	case "balance":
		b.handleBalance(s, i)
	case "coinflip":
		b.handleCoinflip(s, i)
	case "slots":
		b.handleSlots(s, i)
	case "dice":
		b.handleDice(s, i)
	case "clear":
		b.handleClear(s, i)
	}
}

func (b *Bot) handleComponent(s *discordgo.Session, i *discordgo.InteractionCreate) {
	customID := i.MessageComponentData().CustomID

	switch customID {
	case "verify_button":
		b.handleVerifyButtonClick(s, i)
	case "ticket_create_btn":
		b.handleTicketCreateButtonClick(s, i)
	case "ticket_claim":
		b.handleTicketClaim(s, i)
	case "ticket_transcript":
		b.handleTicketTranscript(s, i)
	case "ticket_close":
		b.handleTicketClosePrompt(s, i)
	case "ticket_close_confirm":
		b.handleTicketCloseConfirm(s, i)
	case "ticket_close_cancel":
		b.handleTicketCloseCancel(s, i)
	}
}

func (b *Bot) handleModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) {
	customID := i.ModalSubmitData().CustomID
	if strings.HasPrefix(customID, "modal_verify:") {
		b.handleVerifyModalSubmit(s, i)
		return
	}
	if customID == "modal_ticket_create" {
		b.handleTicketModalSubmit(s, i)
		return
	}
}

func (b *Bot) onGuildMemberAdd(s *discordgo.Session, m *discordgo.GuildMemberAdd) {
	// Auto-Rolle für Bots
	if m.User.Bot {
		cfg, err := b.DB.GetGuildConfig(m.GuildID)
		if err == nil && cfg.BotRoleID != "" {
			_ = s.GuildMemberRoleAdd(m.GuildID, m.User.ID, cfg.BotRoleID)
			log.Printf("[Novacord] Auto-assigned Bot role to %s", m.User.Username)
		}
		return
	}

	// Willkommensnachricht für neue Mitglieder
	guild, err := s.Guild(m.GuildID)
	if err != nil {
		return
	}
	cfg, _ := b.DB.GetGuildConfig(m.GuildID)

	channels, err := s.GuildChannels(m.GuildID)
	if err != nil {
		return
	}

	var targetChannelID string
	for _, ch := range channels {
		if ch.Type == discordgo.ChannelTypeGuildText {
			chLower := strings.ToLower(ch.Name)
			if strings.Contains(chLower, "welcome") || strings.Contains(chLower, "willkommen") || chLower == "allgemein" || chLower == "general" {
				targetChannelID = ch.ID
				break
			}
		}
	}

	if targetChannelID != "" {
		avatarURL := m.User.AvatarURL("256")
		if avatarURL == "" {
			avatarURL = "https://cdn.discordapp.com/embed/avatars/0.png"
		}

		desc := fmt.Sprintf("Herzlich willkommen auf **%s**, <@%s>! Schön, dass du da bist.", guild.Name, m.User.ID)
		if cfg != nil && cfg.VerifyChannelID != "" {
			desc += fmt.Sprintf("\n\n🔒 Bitte schalte dich im Kanal <#%s> frei, um alle Bereiche zu sehen.", cfg.VerifyChannelID)
		}

		embed := &discordgo.MessageEmbed{
			Title:       fmt.Sprintf("👋 Willkommen, %s!", m.User.Username),
			Description: desc,
			Thumbnail: &discordgo.MessageEmbedThumbnail{
				URL: avatarURL,
			},
			Color: 0x9687F4,
			Footer: &discordgo.MessageEmbedFooter{
				Text: fmt.Sprintf("Mitglied #%d auf %s", guild.MemberCount, guild.Name),
			},
		}

		_, _ = s.ChannelMessageSendEmbed(targetChannelID, embed)
	}
}

func (b *Bot) onVoiceStateUpdate(s *discordgo.Session, v *discordgo.VoiceStateUpdate) {
	cfg, err := b.DB.GetGuildConfig(v.GuildID)
	if err != nil || cfg.TempVoiceHubID == "" {
		return
	}

	// 1. User joint dem Temp Voice Hub ("Join to Create")
	if v.ChannelID == cfg.TempVoiceHubID {
		randomNum := rand.Intn(9000) + 1000
		channelName := fmt.Sprintf("🔊 Voice #%d", randomNum)

		// Create dynamic voice channel inside category
		newCh, err := s.GuildChannelCreateComplex(v.GuildID, discordgo.GuildChannelCreateData{
			Name:     channelName,
			Type:     discordgo.ChannelTypeGuildVoice,
			ParentID: cfg.TempVoiceCategoryID,
		})
		if err != nil {
			log.Printf("[Novacord] Failed to create temp voice channel: %v", err)
			return
		}

		// Move member to new channel
		err = s.GuildMemberMove(v.GuildID, v.UserID, &newCh.ID)
		if err != nil {
			log.Printf("[Novacord] Failed to move member to temp voice: %v", err)
		}

		// Register in DB
		_ = b.DB.AddTempChannel(newCh.ID, v.GuildID, v.UserID)
		return
	}

	// 2. User verlässt einen Kanal -> Prüfen ob es ein leerer Temp-Channel ist
	if v.BeforeUpdate != nil && v.BeforeUpdate.ChannelID != "" && v.BeforeUpdate.ChannelID != cfg.TempVoiceHubID {
		isTemp, err := b.DB.IsTempChannel(v.BeforeUpdate.ChannelID)
		if err == nil && isTemp {
			ch, err := s.Channel(v.BeforeUpdate.ChannelID)
			if err == nil && ch != nil {
				guild, err := s.State.Guild(v.GuildID)
				if err == nil {
					userCount := 0
					for _, vs := range guild.VoiceStates {
						if vs.ChannelID == ch.ID {
							userCount++
						}
					}
					if userCount == 0 {
						_, _ = s.ChannelDelete(ch.ID)
						_ = b.DB.RemoveTempChannel(ch.ID)
						log.Printf("[Novacord] Deleted empty temp voice channel %s", ch.Name)
					}
				}
			}
		}
	}
}

// -------------------------------------------------------------
// Commands: Setup (/einrichten)
// -------------------------------------------------------------

func (b *Bot) handleEinrichten(s *discordgo.Session, i *discordgo.InteractionCreate) {
	// Require Administrator permission
	if i.Member == nil || i.Member.Permissions&discordgo.PermissionAdministrator == 0 {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "⛔ Du benötigst Administrator-Rechte, um `/einrichten` auszuführen.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}
	guild, err := s.Guild(i.GuildID)
	confirmed := false
	for _, option := range i.ApplicationCommandData().Options {
		if option.Name == "bestaetigung" && guild != nil && option.StringValue() == guild.Name {
			confirmed = true
		}
	}
	if err != nil || !confirmed {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Content: "Zum Ersetzen aller Kanäle bitte den exakten Servernamen im Feld bestaetigung eingeben. Nachrichten werden gelöscht.", Flags: discordgo.MessageFlagsEphemeral}})
		return
	}

	// Acknowledge interaction (Setup takes a few seconds)
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsEphemeral,
		},
	})

	guildID := i.GuildID

	// 1. Gespeicherten Studio-Entwurf für diese Guild laden
	draft, _, err := b.DB.GetParsedDraft(guildID)
	if err != nil || draft == nil {
		_, _ = s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
			Content: "Für diesen Server ist noch kein Entwurf in Novacord Studio gespeichert. Öffne die Desktop-App, wähle diesen Server und speichere die Struktur. Führe /einrichten danach mit dem Servernamen als Bestätigung aus.",
		})
		return
	}

	// 2. DeployDraft ausführen (Full Reset und 1:1 Aufbau nach Entwurf)
	err = b.DeployDraft(guildID, draft)
	if err != nil {
		_, _ = s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
			Content: fmt.Sprintf("❌ Fehler beim Einrichten der Server-Struktur: %v", err),
		})
		return
	}

	respText := fmt.Sprintf("✅ **Server erfolgreich eingerichtet!**\n\n"+
		"• Entwurf: **%s** angewendet\n"+
		"• Kategorien & Kanäle wurden 1:1 synchronisiert\n"+
		"• Rollen-Berechtigungen und Anti-Spam-Verifizierung sind aktiv\n"+
		"• Support-Ticketsystem ist scharfgeschaltet", draft.Name)

	_, _ = s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
		Content: respText,
	})
}

// -------------------------------------------------------------
// Commands: Casino & Economy
// -------------------------------------------------------------

func (b *Bot) handleDaily(s *discordgo.Session, i *discordgo.InteractionCreate) {
	newBal, success, err := b.DB.ClaimDaily(i.Member.User.ID, i.GuildID, 500)
	if err != nil {
		b.replyEphemeral(s, i, "❌ Fehler beim Abholen der täglichen Belohnung.")
		return
	}

	if !success {
		b.replyEphemeral(s, i, fmt.Sprintf("⏳ Du hast deine tägliche Belohnung heute bereits abgeholt! Aktueller Kontostand: **%d Credits**", newBal))
		return
	}

	b.reply(s, i, fmt.Sprintf("🎁 Du hast deine täglichen **500 Credits** erhalten! Neuer Kontostand: **%d Credits**", newBal))
}

func (b *Bot) handleBalance(s *discordgo.Session, i *discordgo.InteractionCreate) {
	bal, err := b.DB.GetBalance(i.Member.User.ID, i.GuildID)
	if err != nil {
		b.replyEphemeral(s, i, "❌ Fehler beim Abfragen des Kontostands.")
		return
	}
	b.reply(s, i, fmt.Sprintf("💳 Dein Kontostand beträgt: **%d Credits**", bal))
}

func (b *Bot) handleCoinflip(s *discordgo.Session, i *discordgo.InteractionCreate) {
	opts := i.ApplicationCommandData().Options
	choice := strings.ToLower(opts[0].StringValue())
	bet := opts[1].IntValue()

	if bet <= 0 {
		b.replyEphemeral(s, i, "❌ Der Einsatz muss mindestens 1 Credit betragen.")
		return
	}

	bal, _ := b.DB.GetBalance(i.Member.User.ID, i.GuildID)
	if bal < bet {
		b.replyEphemeral(s, i, fmt.Sprintf("❌ Nicht genügend Guthaben! Du hast nur %d Credits.", bal))
		return
	}

	outcomes := []string{"kopf", "zahl"}
	result := outcomes[rand.Intn(len(outcomes))]

	if result == choice {
		newBal, _ := b.DB.UpdateBalance(i.Member.User.ID, i.GuildID, bet)
		b.reply(s, i, fmt.Sprintf("🪙 Die Münze landet auf: **%s**!\n🎉 **Gewonnen!** Du gewinnst +%d Credits. Neuer Stand: **%d Credits**", strings.ToUpper(result), bet, newBal))
	} else {
		newBal, _ := b.DB.UpdateBalance(i.Member.User.ID, i.GuildID, -bet)
		b.reply(s, i, fmt.Sprintf("🪙 Die Münze landet auf: **%s**!\n💀 **Verloren!** Du verlierst %d Credits. Neuer Stand: **%d Credits**", strings.ToUpper(result), bet, newBal))
	}
}

func (b *Bot) handleSlots(s *discordgo.Session, i *discordgo.InteractionCreate) {
	bet := i.ApplicationCommandData().Options[0].IntValue()
	if bet <= 0 {
		b.replyEphemeral(s, i, "❌ Der Einsatz muss mindestens 1 Credit betragen.")
		return
	}

	bal, _ := b.DB.GetBalance(i.Member.User.ID, i.GuildID)
	if bal < bet {
		b.replyEphemeral(s, i, fmt.Sprintf("❌ Nicht genügend Guthaben! Du hast nur %d Credits.", bal))
		return
	}

	icons := []string{"🍒", "🍋", "🔔", "💎", "7️⃣"}
	r1 := icons[rand.Intn(len(icons))]
	r2 := icons[rand.Intn(len(icons))]
	r3 := icons[rand.Intn(len(icons))]

	isJackpot := r1 == r2 && r2 == r3
	isSmallWin := r1 == r2 || r2 == r3 || r1 == r3

	if isJackpot {
		win := bet * 5
		newBal, _ := b.DB.UpdateBalance(i.Member.User.ID, i.GuildID, win)
		b.reply(s, i, fmt.Sprintf("🎰 [ %s | %s | %s ] 🎰\n💥 **JACKPOT!** 3er Treffer! +%d Credits! Neuer Stand: **%d Credits**", r1, r2, r3, win, newBal))
	} else if isSmallWin {
		win := int64(float64(bet) * 1.5)
		newBal, _ := b.DB.UpdateBalance(i.Member.User.ID, i.GuildID, win-bet)
		b.reply(s, i, fmt.Sprintf("🎰 [ %s | %s | %s ] 🎰\n✨ **2er Treffer!** Du gewinnst +%d Credits! Neuer Stand: **%d Credits**", r1, r2, r3, win-bet, newBal))
	} else {
		newBal, _ := b.DB.UpdateBalance(i.Member.User.ID, i.GuildID, -bet)
		b.reply(s, i, fmt.Sprintf("🎰 [ %s | %s | %s ] 🎰\n😢 **Niete!** Du verlierst %d Credits. Neuer Stand: **%d Credits**", r1, r2, r3, bet, newBal))
	}
}

func (b *Bot) handleDice(s *discordgo.Session, i *discordgo.InteractionCreate) {
	bet := i.ApplicationCommandData().Options[0].IntValue()
	if bet <= 0 {
		b.replyEphemeral(s, i, "❌ Der Einsatz muss mindestens 1 Credit betragen.")
		return
	}

	bal, _ := b.DB.GetBalance(i.Member.User.ID, i.GuildID)
	if bal < bet {
		b.replyEphemeral(s, i, fmt.Sprintf("❌ Nicht genügend Guthaben! Du hast nur %d Credits.", bal))
		return
	}

	player := rand.Intn(6) + 1
	house := rand.Intn(6) + 1

	if player > house {
		newBal, _ := b.DB.UpdateBalance(i.Member.User.ID, i.GuildID, bet)
		b.reply(s, i, fmt.Sprintf("🎲 Du: **%d** | Haus: **%d**\n🎉 **Gewonnen!** +%d Credits. Neuer Stand: **%d Credits**", player, house, bet, newBal))
	} else if player < house {
		newBal, _ := b.DB.UpdateBalance(i.Member.User.ID, i.GuildID, -bet)
		b.reply(s, i, fmt.Sprintf("🎲 Du: **%d** | Haus: **%d**\n💀 **Verloren!** -%d Credits. Neuer Stand: **%d Credits**", player, house, bet, newBal))
	} else {
		b.reply(s, i, fmt.Sprintf("🎲 Du: **%d** | Haus: **%d**\n🤝 **Unentschieden!** Einsatz zurück.", player, house))
	}
}

func (b *Bot) handleClear(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Member.Permissions&discordgo.PermissionManageMessages == 0 {
		b.replyEphemeral(s, i, "⛔ Du benötigst `Nachrichten verwalten`-Rechte.")
		return
	}

	count := int(i.ApplicationCommandData().Options[0].IntValue())
	if count < 1 || count > 100 {
		b.replyEphemeral(s, i, "❌ Bitte eine Zahl zwischen 1 und 100 angeben.")
		return
	}

	msgs, err := s.ChannelMessages(i.ChannelID, count, "", "", "")
	if err != nil {
		b.replyEphemeral(s, i, "❌ Fehler beim Abrufen der Nachrichten.")
		return
	}

	msgIDs := make([]string, len(msgs))
	for idx, m := range msgs {
		msgIDs[idx] = m.ID
	}

	_ = s.ChannelMessagesBulkDelete(i.ChannelID, msgIDs)
	b.replyEphemeral(s, i, fmt.Sprintf("🧹 **%d Nachrichten gelöscht!**", len(msgIDs)))
}

// -------------------------------------------------------------
// Helpers
// -------------------------------------------------------------

func (b *Bot) reply(s *discordgo.Session, i *discordgo.InteractionCreate, msg string) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: msg,
		},
	})
}

func (b *Bot) replyEphemeral(s *discordgo.Session, i *discordgo.InteractionCreate, msg string) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: msg,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func intPtr(i int) *int {
	return &i
}
