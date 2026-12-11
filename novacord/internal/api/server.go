package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/benzjeremy/novacord/internal/bot"
	"github.com/benzjeremy/novacord/internal/database"
	"github.com/benzjeremy/novacord/internal/gui"
	"github.com/bwmarrin/discordgo"
)

type Server struct {
	bot         *bot.Bot
	db          *database.DB
	pairingPIN  string
	port        string
	studioToken string

	mu sync.RWMutex
}

func NewServer(port, pairingPIN string, b *bot.Bot, db *database.DB) *Server {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		panic("cannot initialize local session")
	}
	return &Server{
		bot:         b,
		db:          db,
		pairingPIN:  pairingPIN,
		port:        port,
		studioToken: hex.EncodeToString(secret),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Main UI Route (Desktop App & Web Dashboard)
	mux.HandleFunc("/", s.handleStudioApp)

	// API Endpoints (P2P / Local Sync / Pairing)
	mux.HandleFunc("/api/status", s.authMiddleware(s.handleStatus))
	mux.HandleFunc("/api/config", s.authMiddleware(s.handleConfig))
	mux.HandleFunc("/api/update-bot", s.authMiddleware(s.handleUpdateBot))
	mux.HandleFunc("/api/save-credentials", s.handleSaveCredentials)
	mux.HandleFunc("/api/setup-status", s.handleSetupStatus)
	mux.HandleFunc("/api/pair", s.handlePair)

	// Commercial Multi-Server & Module Contract API
	mux.HandleFunc("/api/guilds", s.handleGuildsList)
	mux.HandleFunc("/api/guilds/modules", s.handleGuildModules)
	mux.HandleFunc("/api/guilds/deploy", s.handleDeployLayout)
	mux.HandleFunc("/api/studio/draft", s.handleDraft)
	mux.HandleFunc("/api/bot/connect", s.handleConnect)
	return s.studioSecurity(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
}

// Start is explicitly development-only; desktop mode uses Invoke without a listener.
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", "127.0.0.1:"+s.port)
	if err != nil {
		return err
	}
	s.port = fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
	fmt.Printf("[Novacord development UI] http://127.0.0.1:%s\n", s.port)
	return (&http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}).Serve(listener)
}

func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Pairing-Key")
		if token == "" {
			token = r.URL.Query().Get("key")
		}

		if token != s.pairingPIN {
			http.Error(w, `{"error":"unauthorized","message":"Invalid or missing pairing key"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (s *Server) handlePair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PIN string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	if req.PIN != s.pairingPIN {
		http.Error(w, `{"success":false,"message":"Falscher Pairing-PIN"}`, http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Erfolgreich gekoppelt",
		"version": "1.0.0",
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	isOnline := s.bot.Online()

	var botUser interface{}
	guildCount := 0
	if isOnline {
		botUser = s.bot.Session.State.User
		guildCount = len(s.bot.Session.State.Guilds)
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"online":      isOnline,
		"guild_count": guildCount,
		"bot_user":    botUser,
		"timestamp":   time.Now().Unix(),
	})
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	guildID := r.URL.Query().Get("guild_id")
	if guildID == "" {
		http.Error(w, `{"error":"guild_id is required"}`, http.StatusBadRequest)
		return
	}

	cfg, err := s.db.GetGuildConfig(guildID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cfg)
}

func (s *Server) handleUpdateBot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Username string `json:"username"`
		Status   string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if s.bot != nil && s.bot.Session != nil {
		if req.Status != "" {
			_ = s.bot.Session.UpdateGameStatus(0, req.Status)
		}
		if req.Username != "" {
			_, _ = s.bot.Session.UserUpdate("", req.Username, "")
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func (s *Server) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	token, _ := s.db.GetSetting("discord_token")
	appID, _ := s.db.GetSetting("discord_app_id")
	status, _ := s.db.GetSetting("bot_status")
	isConfigured := token != ""

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"configured":  isConfigured,
		"app_id":      appID,
		"status_text": status,
		"online":      s.bot.Online(),
	})
}

func (s *Server) handleSaveCredentials(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Token  string `json:"token"`
		AppID  string `json:"app_id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.db.SaveCredentialsTx(req.Token, req.AppID, req.Status); err != nil {
		writeStudioError(w, http.StatusInternalServerError, "Fehler beim Speichern der Zugangsdaten: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Zugangsdaten erfolgreich lokal in SQLite gespeichert",
	})
}

func (s *Server) handleGuildsList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	type GuildInfo struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		Icon          string `json:"icon"`
		MemberCount   int    `json:"member_count"`
		BotInstalled  bool   `json:"bot_installed"`
		RolePosition  int    `json:"role_position"`
		RequiredRole  int    `json:"required_role"`
		HasPermission bool   `json:"has_permission"`
	}

	list := make([]GuildInfo, 0)
	if !s.bot.Online() {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"guilds": list, "count": 0, "online": false})
		return
	}
	for _, g := range s.bot.Session.State.Guilds {
		member, err := s.bot.Session.GuildMember(g.ID, s.bot.Session.State.User.ID)
		if err != nil || member == nil {
			continue
		}
		rolePositions := make(map[string]int)
		for _, role := range g.Roles {
			rolePositions[role.ID] = role.Position
		}
		botPosition := 0
		for _, roleID := range member.Roles {
			if rolePositions[roleID] > botPosition {
				botPosition = rolePositions[roleID]
			}
		}
		requiredRole := 1
		permissions := int64(0)
		for _, role := range g.Roles {
			if role.ID == g.ID {
				permissions |= role.Permissions
			}
			for _, id := range member.Roles {
				if role.ID == id {
					permissions |= role.Permissions
				}
			}
		}
		needed := int64(discordgo.PermissionManageChannels | discordgo.PermissionManageRoles)
		hasPermission := botPosition >= requiredRole && (permissions&discordgo.PermissionAdministrator != 0 || permissions&needed == needed)
		list = append(list, GuildInfo{ID: g.ID, Name: g.Name, Icon: g.Icon, MemberCount: g.MemberCount, BotInstalled: true, RolePosition: botPosition, RequiredRole: requiredRole, HasPermission: hasPermission})
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"guilds": list,
		"count":  len(list),
		"online": true,
	})
}

func (s *Server) handleGuildModules(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	guildID := r.URL.Query().Get("guild_id")
	if guildID == "" {
		http.Error(w, `{"error":"guild_id is required"}`, http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodPut || r.Method == http.MethodPost {
		var req struct {
			ModuleKey string                 `json:"module_key"`
			Enabled   bool                   `json:"enabled"`
			Config    map[string]interface{} `json:"config"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		configBytes, _ := json.Marshal(req.Config)
		rev, err := s.db.SetModule(guildID, req.ModuleKey, req.Enabled, string(configBytes))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":    true,
			"module_key": req.ModuleKey,
			"enabled":    req.Enabled,
			"revision":   rev,
		})
		return
	}

	// GET: Liste aller Module für Guild zurückgeben
	dbModules, _ := s.db.ListModules(guildID)
	moduleMap := make(map[string]database.ModuleRecord)
	for _, m := range dbModules {
		moduleMap[m.ModuleKey] = m
	}

	// Standardkatalog definieren (gemäß PowerBot & GalaxyBot Analyse)
	defaultCatalog := []struct {
		Key         string   `json:"key"`
		Label       string   `json:"label"`
		Category    string   `json:"category"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}{
		{Key: "verify", Label: "Verifizierung", Category: "Security", Description: "Interaktiver Button zur Freischaltung von Servermitgliedern", Permissions: []string{"MANAGE_ROLES"}},
		{Key: "tempvoice", Label: "24/7 Temp-Voice", Category: "Voice", Description: "Dynamische Join-to-Create Sprachkanäle mit automatischem Cleanup", Permissions: []string{"MANAGE_CHANNELS", "MOVE_MEMBERS"}},
		{Key: "tickets", Label: "Support Tickets", Category: "Support", Description: "Privates Ticketsystem mit Panel-Embeds und Kanal-Isolation", Permissions: []string{"MANAGE_CHANNELS", "MANAGE_MESSAGES"}},
		{Key: "moderation", Label: "Moderation & AutoMod", Category: "Security", Description: "Warn-, Mute-, Kick- und Ban-System mit konfigurierbaren Mod-Logs", Permissions: []string{"KICK_MEMBERS", "BAN_MEMBERS", "MODERATE_MEMBERS"}},
		{Key: "welcome", Label: "Willkommen & Info", Category: "Community", Description: "Begrüßungs-Embeds und automatische Rollenvergabe für Neulinge", Permissions: []string{"MANAGE_ROLES", "SEND_MESSAGES"}},
		{Key: "economy", Label: "Casino & Economy", Category: "Gaming", Description: "Lokale SQLite-Währung mit Slots, Coinflip, Würfeln und /daily", Permissions: []string{"SEND_MESSAGES"}},
	}

	type OutputModule struct {
		Key         string      `json:"key"`
		Label       string      `json:"label"`
		Category    string      `json:"category"`
		Description string      `json:"description"`
		Enabled     bool        `json:"enabled"`
		Revision    int64       `json:"revision"`
		Config      interface{} `json:"config"`
	}

	var output []OutputModule
	for _, item := range defaultCatalog {
		enabled := false
		var rev int64 = 1
		var cfg interface{} = map[string]interface{}{}

		if rec, exists := moduleMap[item.Key]; exists {
			enabled = rec.Enabled
			rev = rec.Revision
			var parsed map[string]interface{}
			if err := json.Unmarshal([]byte(rec.Config), &parsed); err == nil {
				cfg = parsed
			}
		}

		output = append(output, OutputModule{
			Key:         item.Key,
			Label:       item.Label,
			Category:    item.Category,
			Description: item.Description,
			Enabled:     enabled,
			Revision:    rev,
			Config:      cfg,
		})
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"guild_id": guildID,
		"modules":  output,
	})
}

func (s *Server) handleDeployLayout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeStudioError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		GuildID           string                `json:"guild_id"`
		ServerNameConfirm string                `json:"server_name_confirm"`
		Draft             *database.StudioDraft `json:"draft"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStudioError(w, http.StatusBadRequest, "Ungültiges JSON-Format: "+err.Error())
		return
	}
	if req.GuildID == "" {
		writeStudioError(w, http.StatusBadRequest, "guild_id ist erforderlich")
		return
	}
	if !s.bot.Online() {
		writeStudioError(w, http.StatusServiceUnavailable, "Discord Bot ist offline. Bitte verbinde den Bot vor dem Bereitstellen.")
		return
	}

	var targetGuild *discordgo.Guild
	for _, g := range s.bot.Session.State.Guilds {
		if g.ID == req.GuildID {
			targetGuild = g
			break
		}
	}
	if targetGuild == nil {
		writeStudioError(w, http.StatusNotFound, "Server ist für den verbundenen Bot nicht verfügbar.")
		return
	}

	// Destructive deployment always requires an exact, non-empty confirmation.
	if req.ServerNameConfirm == "" || req.ServerNameConfirm != targetGuild.Name {
		writeStudioError(w, http.StatusBadRequest, fmt.Sprintf("Bestätigung fehlgeschlagen: Eingegebener Servername '%s' stimmt nicht mit '%s' überein.", req.ServerNameConfirm, targetGuild.Name))
		return
	}

	draft := req.Draft
	if draft == nil {
		savedDraft, _, err := s.db.GetParsedDraft(req.GuildID)
		if err != nil || savedDraft == nil {
			writeStudioError(w, http.StatusBadRequest, "Kein Entwurf für diesen Server gespeichert. Bitte speichere deinen Entwurf vor dem Bereitstellen.")
			return
		}
		draft = savedDraft
	}
	draft.Normalize()
	if !draft.Valid() {
		writeStudioError(w, http.StatusBadRequest, "Der Entwurf ist ungültig. Bitte Namen, Rollen und Kanäle prüfen.")
		return
	}

	if err := s.bot.DeployDraft(req.GuildID, draft); err != nil {
		writeStudioError(w, http.StatusInternalServerError, "Fehler beim Bereitstellen auf Discord: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Server-Struktur für '%s' wurde erfolgreich auf Discord bereitgestellt.", targetGuild.Name),
	})
}

func (s *Server) handleStudioApp(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(strings.ReplaceAll(gui.GetStudioHTML(), "{{STUDIO_TOKEN}}", s.studioToken)))
}

const dashboardHTML = `<!DOCTYPE html>
<html lang="de" class="dark">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Novacord Control Dashboard</title>
  <script src="https://cdn.tailwindcss.com"></script>
  <script>
    tailwind.config = {
      darkMode: 'class',
      theme: {
        extend: {
          colors: {
            brand: { 500: '#5865F2', 600: '#4752C4' }
          }
        }
      }
    }
  </script>
  <style>
    body { background-color: #0b0f19; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; }
    .glass { background: rgba(17, 24, 39, 0.7); backdrop-filter: blur(12px); border: 1px solid rgba(255, 255, 255, 0.08); }
  </style>
</head>
<body class="text-slate-100 min-h-screen flex flex-col">

  <!-- Header -->
  <header class="border-b border-slate-800 glass sticky top-0 z-50 px-6 py-4 flex items-center justify-between">
    <div class="flex items-center space-x-3">
      <div class="w-10 h-10 rounded-xl bg-gradient-to-tr from-brand-500 to-indigo-400 flex items-center justify-center font-bold text-lg shadow-lg shadow-brand-500/30">
        N
      </div>
      <div>
        <h1 class="font-bold text-lg leading-tight tracking-wide">Novacord</h1>
        <p class="text-xs text-slate-400">Enterprise Engine & Local Controller</p>
      </div>
    </div>
    <div class="flex items-center space-x-3">
      <span id="status-badge" class="px-3 py-1 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 flex items-center gap-1.5">
        <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
        Verbunden
      </span>
      <button onclick="disconnect()" class="px-3 py-1.5 rounded-lg text-xs bg-slate-800 hover:bg-slate-700 text-slate-300 transition">Abmelden</button>
    </div>
  </header>

  <!-- Main Content -->
  <main class="flex-1 max-w-6xl w-full mx-auto p-6 grid grid-cols-1 md:grid-cols-3 gap-6">

    <!-- Card 1: Bot Profile & Live Stats -->
    <section class="glass rounded-2xl p-6 flex flex-col justify-between">
      <div>
        <h2 class="text-sm font-semibold text-slate-400 uppercase tracking-wider mb-4">Bot Status</h2>
        <div class="flex items-center space-x-4 mb-6">
          <div class="w-16 h-16 rounded-2xl bg-slate-800 border border-slate-700 flex items-center justify-center text-2xl font-bold text-brand-500">
            🤖
          </div>
          <div>
            <h3 id="bot-name" class="font-bold text-xl">Novacord Bot</h3>
            <p id="bot-tag" class="text-xs text-slate-400">#0000 · v1.0.0</p>
          </div>
        </div>

        <div class="space-y-3">
          <div class="flex justify-between items-center text-sm py-2 border-b border-slate-800/60">
            <span class="text-slate-400">Server (Guilds)</span>
            <span id="guild-count" class="font-mono font-bold text-white">0</span>
          </div>
          <div class="flex justify-between items-center text-sm py-2 border-b border-slate-800/60">
            <span class="text-slate-400">Temp-Voice Hubs</span>
            <span class="font-mono font-bold text-emerald-400">Aktiv</span>
          </div>
          <div class="flex justify-between items-center text-sm py-2">
            <span class="text-slate-400">Verifizierung</span>
            <span class="font-mono font-bold text-emerald-400">Aktiv</span>
          </div>
        </div>
      </div>

      <div class="mt-6 pt-4 border-t border-slate-800">
        <label class="block text-xs font-semibold text-slate-400 mb-2">Bot Status-Text ändern</label>
        <div class="flex gap-2">
          <input type="text" id="status-input" placeholder="z. B. 🛡️ /einrichten" class="w-full bg-slate-900 border border-slate-700 rounded-xl px-3 py-2 text-sm focus:outline-none focus:border-brand-500">
          <button onclick="updateStatus()" class="bg-brand-500 hover:bg-brand-600 px-4 py-2 rounded-xl text-sm font-semibold transition">Setzen</button>
        </div>
      </div>
    </section>

    <!-- Card 2: Server Wizard (/einrichten Details) -->
    <section class="glass rounded-2xl p-6 md:col-span-2 flex flex-col justify-between">
      <div>
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-sm font-semibold text-slate-400 uppercase tracking-wider">Server-Architektur</h2>
          <span class="text-xs bg-brand-500/10 text-brand-500 border border-brand-500/20 px-2.5 py-0.5 rounded-full font-medium">Befehl: /einrichten</span>
        </div>
        <p class="text-sm text-slate-300 mb-6">
          Novacord baut per Slash-Command atomar das ideale Community- & Developer-Layout auf Discord auf:
        </p>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="bg-slate-900/60 border border-slate-800 rounded-xl p-4">
            <h4 class="font-semibold text-sm text-indigo-400 mb-2 flex items-center gap-2">🛡️ SERVER-INFO</h4>
            <ul class="text-xs space-y-1.5 text-slate-400 font-mono">
              <li># rules</li>
              <li># announcements</li>
              <li># verify <span class="text-emerald-400">(Button Embed)</span></li>
              <li># support-tickets</li>
              <li># mod-logs</li>
            </ul>
          </div>

          <div class="bg-slate-900/60 border border-slate-800 rounded-xl p-4">
            <h4 class="font-semibold text-sm text-sky-400 mb-2 flex items-center gap-2">💬 COMMUNITY & DEV</h4>
            <ul class="text-xs space-y-1.5 text-slate-400 font-mono">
              <li># general · media · bot-commands</li>
              <li># go-lang · rust-lang · dev-help</li>
            </ul>
          </div>

          <div class="bg-slate-900/60 border border-slate-800 rounded-xl p-4 sm:col-span-2">
            <h4 class="font-semibold text-sm text-emerald-400 mb-2 flex items-center gap-2">🎧 24/7 DYNAMIC VOICE ENGINE</h4>
            <p class="text-xs text-slate-400 mb-2">
              Kanal: <span class="font-mono text-white">➕ Join to Create</span>. Spawnt sofort temporäre Räume für beitretende Mitglieder und räumt sie beim Verlassen restlos auf.
            </p>
          </div>
        </div>
      </div>

      <div class="mt-6 pt-4 border-t border-slate-800 flex justify-between items-center">
        <span class="text-xs text-slate-500 font-mono">Zero Cloud-Tracking · Standalone Runner</span>
        <a href="https://novacord.benzjeremy.pp.ua" target="_blank" class="text-xs text-brand-500 hover:underline">Website besuchen →</a>
      </div>
    </section>

  </main>

  <script>
    const pairingKey = new URLSearchParams(window.location.search).get('key') || localStorage.getItem('novacord_key') || '';
    if (pairingKey) localStorage.setItem('novacord_key', pairingKey);

    async function loadStatus() {
      try {
        const res = await fetch('/api/status?key=' + encodeURIComponent(pairingKey));
        if (res.status === 401) {
          const pin = prompt('Bitte Pairing-PIN eingeben:');
          if (pin) {
            localStorage.setItem('novacord_key', pin);
            window.location.search = '?key=' + encodeURIComponent(pin);
          }
          return;
        }
        const data = await res.json();
        if (data.online) {
          document.getElementById('bot-name').innerText = data.bot_user.username;
          document.getElementById('bot-tag').innerText = '#' + data.bot_user.discriminator + ' · ID: ' + data.bot_user.id;
          document.getElementById('guild-count').innerText = data.guild_count;
        }
      } catch (e) {
        console.error(e);
      }
    }

    async function updateStatus() {
      const text = document.getElementById('status-input').value;
      if (!text) return;
      await fetch('/api/update-bot?key=' + encodeURIComponent(pairingKey), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ status: text })
      });
      alert('Status aktualisiert!');
    }

    function disconnect() {
      localStorage.removeItem('novacord_key');
      window.location.search = '';
    }

    loadStatus();
    setInterval(loadStatus, 5000);
  </script>
</body>
</html>`
