package capture

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/HappyLadySauce/Beehive-Proxy/internal/mitm"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/session"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/storage"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Service struct {
	logger     *zap.Logger
	redirector *Redirector
	store      *storage.SQLite
	proxy      *mitm.Proxy
	activeID   string
	mu         sync.Mutex
}

func NewService(logger *zap.Logger, redirector *Redirector, store *storage.SQLite, proxy *mitm.Proxy) *Service {
	return &Service{
		logger:     logger,
		redirector: redirector,
		store:      store,
		proxy:      proxy,
	}
}

func (s *Service) StartCapture(ctx context.Context, req StartCaptureRequest, proxyBind string) (StartCaptureResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeID != "" {
		return StartCaptureResponse{}, errors.New(ErrCaptureBusy)
	}
	if req.MaxBodyBytes <= 0 {
		req.MaxBodyBytes = 1 << 20
	}
	if err := s.redirector.Start(ctx, req, proxyBind); err != nil {
		return StartCaptureResponse{}, err
	}
	s.activeID = uuid.NewString()
	resp := StartCaptureResponse{
		CaptureID: s.activeID,
		StartedAt: time.Now().UTC(),
	}
	s.logger.Info("capture started", zap.String("captureId", s.activeID))
	return resp, nil
}

func (s *Service) StopCapture(_ context.Context, req StopCaptureRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeID == "" || (req.CaptureID != "" && req.CaptureID != s.activeID) {
		return errors.New(ErrCaptureMissing)
	}
	s.redirector.Stop()
	s.activeID = ""
	s.logger.Info("capture stopped")
	return nil
}

func (s *Service) QuerySessions(ctx context.Context, q SessionQuery) ([]session.AggregatedSession, error) {
	return s.store.QuerySessions(ctx, storage.SessionQuery{
		PID:        q.PID,
		AppName:    q.AppName,
		Host:       q.Host,
		StatusCode: q.StatusCode,
		Keyword:    q.Keyword,
		FromTS:     q.FromTS,
		ToTS:       q.ToTS,
		Page:       q.Page,
		PageSize:   q.PageSize,
	})
}

func (s *Service) GetSessionByID(ctx context.Context, id string) (session.AggregatedSession, error) {
	return s.store.GetSessionByID(ctx, id)
}
