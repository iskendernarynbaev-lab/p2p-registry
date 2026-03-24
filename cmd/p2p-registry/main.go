package main

import (
	"fmt"
	"os"

	_ "github.com/iskendernarynbaev-lab/p2p-registry/docs"
	"github.com/iskendernarynbaev-lab/p2p-registry/internal/app"
	"github.com/iskendernarynbaev-lab/p2p-registry/internal/logger"

	"go.uber.org/zap"
)

// @title P2P Registry API
// @version 1.0
// @description HTTP service for registering and resolving P2P node public keys.
// @BasePath /
func main() {
	l, err := logger.Init()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		_ = l.Sync()
	}()

	if err := app.Run(); err != nil {
		zap.L().Error("application error", zap.Error(err))
		os.Exit(1)
	}
}
