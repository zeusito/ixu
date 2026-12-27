package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend/adapters/http/controllers"
	"backend/platform/configurer"
	"backend/platform/logger"
	"backend/platform/server"
)

func main() {
	// Parse flags
	cfgPath := flag.String("config", "resources/config.toml", "Path to the configuration file")
	flag.Parse()

	// Configure the logger before loading configurations
	logger.MustConfigureSlog()

	// Load configurations
	cfg, err := configurer.LoadConfigurations(*cfgPath)
	if err != nil {
		slog.Error("error loading configurations", slog.Any("error", err))
		panic(err)
	}

	// Configure the server with the loaded configurations
	srvCfg := server.DefaultConfig()
	srvCfg.Port = cfg.Server.Port
	svr := server.NewDefaultServer(srvCfg)

	// Controllers
	_ = controllers.NewHealthCheck(svr.Router)

	// Start the server in a separate goroutine
	go func() {
		if err := svr.Start(); err != nil {
			slog.Error("error starting server", slog.Any("error", err))
			panic(err)
		}
	}()

	// Wait for interrupt signal and gracefully shut down the server
	gracefulShutdown(svr)
}

func gracefulShutdown(svr *server.Server) {
	// Wait for the interrupt signal to gracefully shut down the server with a timeout of 10 seconds.
	// Use a buffered channel to avoid missing signals as recommended for signal.Notify
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	// Signal acquired, starting to shut down all systems
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := svr.Shutdown(ctx); err != nil {
		slog.Warn("failed to shut down server gracefully", slog.Any("error", err))
	}
}
