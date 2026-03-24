package app

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/iskendernarynbaev-lab/p2p-registry/internal/repository"

	"github.com/iskendernarynbaev-lab/p2p-registry/internal/config"
	"github.com/iskendernarynbaev-lab/p2p-registry/internal/database"
	"github.com/iskendernarynbaev-lab/p2p-registry/internal/httpapi"
	"github.com/iskendernarynbaev-lab/p2p-registry/internal/service"

	"go.uber.org/zap"
)

func Run() error {
	cfg, err := config.Load(config.DefaultPath)
	if err != nil {
		return err
	}

	zap.L().Info("initializing postgres connection")
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPing()

	db, err := database.OpenPostgres(pingCtx, cfg.Database)
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			zap.L().Error("failed to close postgres connection", zap.Error(err))
		}
	}(db)
	zap.L().Info("postgres initialized and connected")

	repo := repository.NewNodeRepository(db)
	svc := service.NewNodeService(repo)
	handler := httpapi.NewHandler(svc)
	server := httpapi.NewServer(cfg.HTTPAddr, handler.Routes())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()

		zap.L().Info("shutting down HTTP server", zap.Duration("timeout", cfg.ShutdownTimeout))
		if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
			zap.L().Error("graceful shutdown failed", zap.Error(shutdownErr))
		}
	}()

	zap.L().Info("P2P registry listening", zap.String("listen_addr", cfg.HTTPAddr))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	zap.L().Info("server stopped")
	return nil
}
