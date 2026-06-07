package main

import (
	"log"
	"os"

	"plane-discord-reminder/internal/config"
	"plane-discord-reminder/internal/reminder"
)

func main() {
	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[plane-reminder] ")

	cfg, err := config.Load()
	if err != nil {
		log.Printf("Config error: %v", err)
		os.Exit(1)
	}

	svc := reminder.New(cfg)
	if err := svc.Run(); err != nil {
		log.Printf("Error: %v", err)
		os.Exit(1)
	}
}
