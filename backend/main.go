package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"vyaparvoice/data"
	"vyaparvoice/handlers"
	"vyaparvoice/nlu"
	"vyaparvoice/relay"
)

func main() {
	port := strings.TrimSpace(os.Getenv("BACKEND_PORT"))
	if port == "" {
		port = "8080"
	}

	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		resp, err := (&http.Client{Timeout: 2 * time.Second}).Get("http://127.0.0.1:" + port + "/health")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		os.Exit(0)
	}

	cfg := relay.DetectConfig()
	store := data.NewStore()
	engine := nlu.NewEngine(store)
	srv := handlers.NewServer(store, engine, cfg)

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("VyaparVoice Go Relay starting on :%s (mode=%s, zeroSecretKey=%v)", port, cfg.EffectiveMode, cfg.ZeroSecretKey)

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}
