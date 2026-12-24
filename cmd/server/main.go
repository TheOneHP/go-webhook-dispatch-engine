package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TheOneHP/go-webhook-dispatch-engine/internal/engine"
	"github.com/TheOneHP/go-webhook-dispatch-engine/internal/httpapi"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	secret := os.Getenv("WEBHOOK_SECRET")
	if secret == "" {
		secret = "dev-webhook-secret"
		log.Println("WARNING: WEBHOOK_SECRET not set, using development fallback")
	}

	dispatcher := engine.NewDispatcher(10*time.Minute, nil)
	handler := httpapi.NewServer(dispatcher, secret)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("go-webhook-dispatch-engine listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
