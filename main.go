package main

import (
	"log"

	"github.com/takiuddinahmed/goauthx/config"
	"github.com/takiuddinahmed/goauthx/internal/delivery/http"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	

	// Initialize and run server
	serverManager := http.NewServerManager(cfg)
	if err := serverManager.Run(); err != nil {
		log.Fatalf("Error running server: %v", err)
	}
}
