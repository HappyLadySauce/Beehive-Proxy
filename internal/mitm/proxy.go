package mitm

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/HappyLadySauce/Beehive-Proxy/internal/process"
	"github.com/HappyLadySauce/Beehive-Proxy/internal/session"
	"github.com/elazarl/goproxy"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Proxy struct {
	server   *http.Server
	logger   *zap.Logger
	bus      *session.Bus
	resolver *process.Resolver
	maxBody  int64
}

func New(bind string, bus *session.Bus, resolver *process.Resolver, logger *zap.Logger, maxBody int64, decryptHTTPS bool, upstreamTimeout time.Duration) *Proxy {
	proxy := goproxy.NewProxyHttpServer()
	proxy.Verbose = false
	if decryptHTTPS {
		proxy.OnRequest().HandleConnect(goproxy.AlwaysMitm)
	}
	proxy.Tr = &http.Transport{
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: false}, //nolint:gosec
		ResponseHeaderTimeout: upstreamTimeout,
	}

	instance := &Proxy{
		logger:   logger,
		bus:      bus,
		resolver: resolver,
		maxBody:  maxBody,
	}

	proxy.OnRequest().DoFunc(instance.onRequest)
	proxy.OnResponse().DoFunc(instance.onResponse)

	instance.server = &http.Server{
		Addr:              bind,
		Handler:           proxy,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return instance
}

func (p *Proxy) Start() error {
	p.logger.Info("proxy server starting")
	err := p.server.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func (p *Proxy) Stop(ctx context.Context) error {
	return p.server.Shutdown(ctx)
}

func (p *Proxy) onRequest(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
	key := uuid.NewString()
	ctx.UserData = key
	meta := p.resolver.ResolveByLocalAddr(req.RemoteAddr)
	body, _ := limitedBodyRead(req.Body, p.maxBody)
	req.Body = io.NopCloser(strings.NewReader(string(body)))

	headers := flattenHeaders(req.Header)
	event := session.Event{
		Type:        session.EventRequest,
		StreamKey:   key,
		Connection:  req.RemoteAddr,
		Timestamp:   time.Now(),
		PID:         meta.PID,
		ProcessName: meta.ProcessName,
		Method:      req.Method,
		URL:         req.URL.String(),
		Host:        req.Host,
		ReqHeaders:  headers,
		ReqBody:     body,
		Meta: map[string]any{
			"proto": req.Proto,
		},
	}
	if err := p.bus.Publish(event); err != nil {
		p.logger.Warn("dropping request event", zap.Error(err))
	}
	return req, nil
}

func (p *Proxy) onResponse(resp *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
	if resp == nil || resp.Request == nil {
		return resp
	}
	key, _ := ctx.UserData.(string)
	if key == "" {
		key = uuid.NewString()
	}
	meta := p.resolver.ResolveByLocalAddr(resp.Request.RemoteAddr)
	body, _ := limitedBodyRead(resp.Body, p.maxBody)
	resp.Body = io.NopCloser(strings.NewReader(string(body)))

	event := session.Event{
		Type:        session.EventResponse,
		StreamKey:   key,
		Connection:  resp.Request.RemoteAddr,
		Timestamp:   time.Now(),
		PID:         meta.PID,
		ProcessName: meta.ProcessName,
		Method:      resp.Request.Method,
		URL:         resp.Request.URL.String(),
		Host:        resp.Request.Host,
		StatusCode:  resp.StatusCode,
		ResHeaders:  flattenHeaders(resp.Header),
		ResBody:     body,
	}
	if err := p.bus.Publish(event); err != nil {
		p.logger.Warn("dropping response event", zap.Error(err))
	}
	return resp
}

func flattenHeaders(in http.Header) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = strings.Join(v, ";")
	}
	return out
}

func limitedBodyRead(body io.ReadCloser, max int64) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	defer body.Close()
	if max <= 0 {
		return io.ReadAll(body)
	}
	return io.ReadAll(io.LimitReader(body, max))
}
