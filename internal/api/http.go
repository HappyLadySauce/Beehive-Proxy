package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/HappyLadySauce/Beehive-Proxy/internal/capture"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/session"
	"go.uber.org/zap"
)

type Server struct {
	httpServer *http.Server
	logger     *zap.Logger
	svc        *capture.Service
	metricsFn  func() map[string]int64
	streamHub  *session.StreamHub
}

func New(bind string, svc *capture.Service, logger *zap.Logger, readTimeout time.Duration, writeTimeout time.Duration, metricsFn func() map[string]int64, streamHub *session.StreamHub) *Server {
	instance := &Server{svc: svc, logger: logger, metricsFn: metricsFn, streamHub: streamHub}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", instance.health)
	mux.HandleFunc("/v1/metrics", instance.metrics)
	mux.HandleFunc("/v1/capture/start", instance.startCapture)
	mux.HandleFunc("/v1/capture/stop", instance.stopCapture)
	mux.HandleFunc("/v1/sessions", instance.querySessions)
	mux.HandleFunc("/v1/sessions/", instance.getSessionByID)
	mux.HandleFunc("/v1/stream/events", instance.streamEvents)

	instance.httpServer = &http.Server{
		Addr:         bind,
		Handler:      recoverMiddleware(mux, logger),
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}
	return instance
}

func (s *Server) Start() error {
	s.logger.Info("api server starting", zap.String("addr", s.httpServer.Addr))
	err := s.httpServer.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func (s *Server) Stop(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) metrics(w http.ResponseWriter, _ *http.Request) {
	if s.metricsFn == nil {
		writeJSON(w, http.StatusOK, map[string]int64{})
		return
	}
	writeJSON(w, http.StatusOK, s.metricsFn())
}

func (s *Server) startCapture(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, capture.ErrInvalidRequest, "method not allowed")
		return
	}
	var req capture.StartCaptureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, capture.ErrInvalidRequest, err.Error())
		return
	}
	resp, err := s.svc.StartCapture(r.Context(), req, "")
	if err != nil {
		code := http.StatusInternalServerError
		if strings.Contains(err.Error(), capture.ErrCaptureBusy) {
			code = http.StatusConflict
		}
		writeErr(w, code, capture.ErrInternal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) stopCapture(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, capture.ErrInvalidRequest, "method not allowed")
		return
	}
	var req capture.StopCaptureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, capture.ErrInvalidRequest, err.Error())
		return
	}
	if err := s.svc.StopCapture(r.Context(), req); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errors.New(capture.ErrCaptureMissing)) || strings.Contains(err.Error(), capture.ErrCaptureMissing) {
			status = http.StatusNotFound
		}
		writeErr(w, status, capture.ErrInternal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

func (s *Server) querySessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, capture.ErrInvalidRequest, "method not allowed")
		return
	}
	query := capture.SessionQuery{
		PID:        toInt(r.URL.Query().Get("pid")),
		AppName:    r.URL.Query().Get("appName"),
		Host:       r.URL.Query().Get("host"),
		StatusCode: toInt(r.URL.Query().Get("statusCode")),
		Keyword:    r.URL.Query().Get("keyword"),
		Page:       toInt(r.URL.Query().Get("page")),
		PageSize:   toInt(r.URL.Query().Get("pageSize")),
	}
	fromTS, _ := time.Parse(time.RFC3339, r.URL.Query().Get("fromTs"))
	toTS, _ := time.Parse(time.RFC3339, r.URL.Query().Get("toTs"))
	query.FromTS, query.ToTS = fromTS, toTS

	items, err := s.svc.QuerySessions(r.Context(), query)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, capture.ErrInternal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) getSessionByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, capture.ErrInvalidRequest, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/v1/sessions/")
	item, err := s.svc.GetSessionByID(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, capture.ErrCaptureMissing, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) streamEvents(w http.ResponseWriter, r *http.Request) {
	if s.streamHub == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"message": "event stream unavailable"})
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, capture.ErrInternal, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := s.streamHub.Subscribe()
	defer s.streamHub.Unsubscribe(ch)

	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			_, _ = fmt.Fprint(w, ": keep-alive\n\n")
			flusher.Flush()
		case event := <-ch:
			payload, err := json.Marshal(event)
			if err != nil {
				s.logger.Error("failed to marshal stream event", zap.Error(err))
				continue
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}

func toInt(raw string) int {
	n, _ := strconv.Atoi(raw)
	return n
}

func writeErr(w http.ResponseWriter, status int, code string, msg string) {
	writeJSON(w, status, capture.ErrorResponse{Code: code, Message: msg})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func recoverMiddleware(next http.Handler, logger *zap.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered", zap.Any("panic", rec))
				writeErr(w, http.StatusInternalServerError, capture.ErrInternal, "internal panic")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func SessionToEvent(ses session.AggregatedSession) session.Event {
	return session.Event{
		Type:        session.EventResponse,
		StreamKey:   ses.StreamKey,
		Timestamp:   ses.UpdatedAt,
		PID:         ses.PID,
		ProcessName: ses.ProcessName,
		Method:      ses.Method,
		URL:         ses.URL,
		Host:        ses.Host,
		StatusCode:  ses.StatusCode,
		ReqHeaders:  ses.ReqHeaders,
		ResHeaders:  ses.ResHeaders,
		ReqBody:     ses.ReqBody,
		ResBody:     ses.ResBody,
		LatencyMS:   ses.LatencyMS,
		ErrMsg:      ses.Error,
	}
}
