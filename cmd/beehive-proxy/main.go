package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/HappyLadySauce/Beehive-Proxy/internal/app"
	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer logger.Sync() //nolint:errcheck

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	instance, err := app.New(ctx, logger)
	if err != nil {
		logger.Fatal("failed to create app", zap.Error(err))
	}

	if err := instance.Start(ctx); err != nil {
		logger.Fatal("failed to start app", zap.Error(err))
	}

	<-ctx.Done()
	if err := instance.Stop(context.Background()); err != nil {
		logger.Error("failed to stop app", zap.Error(err))
	}
}
