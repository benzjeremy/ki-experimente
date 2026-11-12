package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/benzjeremy/novacord/internal/api"
	"github.com/benzjeremy/novacord/internal/bot"
	"github.com/benzjeremy/novacord/internal/database"
	"github.com/benzjeremy/novacord/internal/gui"
)

func main() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	defaultDB := filepath.Join(configDir, "novacord", "novacord.db")
	// Preserve an existing workspace database rather than silently starting empty.
	if _, err := os.Stat("novacord.db"); err == nil {
		defaultDB = "novacord.db"
	}
	dbPath := flag.String("db", defaultDB, "SQLite database path")
	headless := flag.Bool("headless", false, "Run the bot engine without a window or UI listener")
	devUI := flag.Bool("dev-ui", false, "Explicitly enable the development browser preview")
	port := flag.String("port", "0", "Development preview port; 0 chooses a free port")
	flag.Parse()
	db, err := database.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	token, err := db.GetSetting("discord_token")
	if err != nil {
		log.Fatalf("Cannot read credentials: %v", err)
	}
	if env := os.Getenv("DISCORD_TOKEN"); env != "" {
		token = env
	}
	appID, err := db.GetSetting("discord_app_id")
	if err != nil {
		log.Fatal(err)
	}
	if env := os.Getenv("DISCORD_APP_ID"); env != "" {
		appID = env
	}
	var b *bot.Bot
	if token != "" {
		b, err = bot.New(bot.Config{Token: token, AppID: appID}, db)
		if err == nil {
			err = b.Start()
		}
		if err != nil {
			log.Print("Discord connection failed; local editor remains available.")
			if b != nil {
				_ = b.Close()
			}
			b = nil
		}
	}
	server := api.NewServer("0", "", b, db)
	defer server.Close()
	if *devUI {
		log.Print("Development preview explicitly enabled.")
		devServer := api.NewServer(*port, "", b, db)
		if err := devServer.Start(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *headless {
		log.Print("Novacord engine running. No UI listener.")
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		return
	}
	log.Print("Starting native Novacord Studio. No HTTP listener.")
	if err := gui.NewApp(server.NativeHTML(), server.Invoke).Run(); err != nil {
		log.Fatal(err)
	}
}
