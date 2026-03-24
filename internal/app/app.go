package app

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"p2pregistry/internal/config"
	"p2pregistry/internal/httpapi"
	"p2pregistry/internal/repository/memory"
	"p2pregistry/internal/service"
)

func Run() error {
	cfg, err := config.Load(config.DefaultPath)
	if err != nil {
		return err
	}

	repo := memory.NewNodeRepository()
	svc := service.NewNodeService(repo)
	handler := httpapi.NewHandler(svc)
	server := httpapi.NewServer(cfg.HTTPAddr, handler.Routes())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()

		log.Printf("shutting down HTTP server (timeout=%s)", cfg.ShutdownTimeout)
		if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
			log.Printf("graceful shutdown failed: %v", shutdownErr)
		}
	}()

	log.Printf("P2P registry listening on %s", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	log.Println("server stopped")
	return nil
}
