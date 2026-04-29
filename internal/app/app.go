package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/HappyLadySauce/Beehive-Proxy/internal/api"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/capture"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/config"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/mitm"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/process"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/session"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/storage"
	"go.uber.org/zap"
)

type App struct {
	cfg       config.Config
	logger    *zap.Logger
	api       *api.Server
	proxy     *mitm.Proxy
	store     *storage.SQLite
	bus       *session.Bus
	streamHub *session.StreamHub
	assembler *session.Assembler
	resolver  *process.Resolver
	capture   *capture.Service
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

func New(_ context.Context, logger *zap.Logger) (*App, error) {
	cfg := config.Load()
	store, err := storage.NewSQLite(cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	bus := session.NewBus(cfg.EventQueueSize)
	streamHub := session.NewStreamHub()
	resolver := process.NewResolver(2 * time.Second)
	assembler := session.NewAssembler(30*time.Second, cfg.MaxBodyBytes, cfg.MaskHeaders, func(item session.AggregatedSession) {
		saveCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := store.SaveSession(saveCtx, item); err != nil {
			logger.Error("failed to save session", zap.Error(err))
		}
	})

	proxy := mitm.New(cfg.ProxyBind, bus, resolver, logger, cfg.MaxBodyBytes, cfg.EnableTLSDecrypt, cfg.UpstreamTimeout)
	captureService := capture.NewService(logger, capture.NewRedirector(logger), store, proxy)
	apiServer := api.New(cfg.APIBind, captureService, logger, cfg.ReadTimeout, cfg.WriteTimeout, bus.Snapshot, streamHub)

	return &App{
		cfg:       cfg,
		logger:    logger,
		api:       apiServer,
		proxy:     proxy,
		store:     store,
		bus:       bus,
		streamHub: streamHub,
		assembler: assembler,
		resolver:  resolver,
		capture:   captureService,
	}, nil
}

func (a *App) Start(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	a.cancel = cancel

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		a.resolver.Start(runCtx)
	}()

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		a.bus.Consume(runCtx, func(event session.Event) {
			a.streamHub.Publish(event)
			a.assembler.Ingest(event)
		})
	}()

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
				a.assembler.ReapExpired()
			}
		}
	}()

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
				stats := a.bus.Snapshot()
				a.logger.Info("runtime metrics",
					zap.Int64("queueLen", stats["queueLen"]),
					zap.Int64("published", stats["published"]),
					zap.Int64("dropped", stats["dropped"]),
				)
			}
		}
	}()

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		if err := a.proxy.Start(); err != nil {
			a.logger.Error("proxy server exited", zap.Error(err))
			cancel()
		}
	}()

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		if err := a.api.Start(); err != nil {
			a.logger.Error("api server exited", zap.Error(err))
			cancel()
		}
	}()
	return nil
}

func (a *App) Stop(ctx context.Context) error {
	if a.cancel != nil {
		a.cancel()
	}
	var errs []error
	if err := a.api.Stop(ctx); err != nil {
		errs = append(errs, err)
	}
	if err := a.proxy.Stop(ctx); err != nil {
		errs = append(errs, err)
	}
	a.wg.Wait()
	if err := a.store.Close(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
