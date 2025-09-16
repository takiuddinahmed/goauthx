package http

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/takiuddinahmed/goauthx/config"
)

type ServerManager struct {
	server *Server
}

func NewServerManager(cfg *config.Config) *ServerManager {
	return &ServerManager{
		server: NewServer(cfg),
	}
}

func (sm *ServerManager) Run() error {
	// Channel to listen for errors coming from the listener.
	serverErrors := make(chan error, 1)

	// Channel to listen for an interrupt or terminate signal from the OS.
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Start the server
	go func() {
		log.Printf("Starting server on port %s", sm.server.config.Server.Port)
		serverErrors <- sm.server.Start()
	}()

	// Blocking main and waiting for shutdown.
	select {
	case err := <-serverErrors:
		log.Printf("Error starting server: %v", err)
		return err

	case sig := <-shutdown:
		log.Printf("Start shutdown: %v", sig)

		// Give outstanding requests a deadline for completion.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Asking listener to shut down and shed load.
		if err := sm.server.Shutdown(ctx); err != nil {
			log.Printf("Graceful shutdown did not complete in %v: %v", 10*time.Second, err)
			if err := sm.server.Shutdown(context.Background()); err != nil {
				log.Printf("Error shutting down server: %v", err)
				return err
			}
		}
	}

	return nil
}
