package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nurbol/triton-inference-service/internal/api"
	internalConfig "github.com/nurbol/triton-inference-service/internal/config"
	"github.com/nurbol/triton-inference-service/internal/triton"
)

func main() {
	// 1. Load Configuration
	cfg, err := internalConfig.Load("config/config.yaml")
	if err != nil {
		// Fallback to defaults or env vars if needed, but for now fatal
		log.Printf("Failed to load config: %v, using defaults", err)
		cfg = &internalConfig.Config{
			Server: internalConfig.ServerConfig{Port: 8080},
			Triton: internalConfig.TritonConfig{
				URL:            "localhost:8001",
				ConnectTimeout: 5000,
			},
		}
	}

	// 2. Initialize Triton Client
	log.Printf("Connecting to Triton at %s...", cfg.Triton.URL)
	tritonClient, err := triton.NewClient(cfg.Triton)
	if err != nil {
		log.Fatalf("Failed to create Triton client: %v", err)
	}
	defer tritonClient.Close()

	// 3. Initialize API Server
	srv := api.NewServer(tritonClient)
	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: srv,
	}

	// 4. Start Server
	go func() {
		log.Printf("Starting server on port %d...", cfg.Server.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// 5. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
