package main

import (
	"context"
	"goapi/internal/api/middleware"
	"goapi/internal/api/server"
	data "goapi/internal/api/service/data"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger := log.New(os.Stdout, "", log.LstdFlags)
	// Use mock data service so we can run without sqlite/cgo in this debug build
	ds := &data.MockDataServiceSuccessful{}

	srv := server.NewServer(ctx, ds, logger)

	// Graceful shutdown on SIGINT/SIGTERM
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		logger.Println("Signal received, shutting down...")
		_ = srv.Shutdown()
		cancel()
	}()

	// Start server
	if err := srv.Start(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("Server failed: %v", err)
	}

	logger.Println("Server stopped")
	time.Sleep(100 * time.Millisecond)
}
