//go:build windows

package capture

import (
	"context"
	"fmt"
	"sync/atomic"

	"go.uber.org/zap"
)

type Redirector struct {
	logger  *zap.Logger
	running atomic.Bool
}

func NewRedirector(logger *zap.Logger) *Redirector {
	return &Redirector{logger: logger}
}

func (r *Redirector) Start(_ context.Context, req StartCaptureRequest, proxyBind string) error {
	if !r.running.CompareAndSwap(false, true) {
		return fmt.Errorf("%s: redirector already running", ErrCaptureBusy)
	}
	// English: In MVP we keep redirection as a pluggable point and use explicit proxy mode.
	// 中文: MVP 阶段将重定向能力设计为可插拔点，默认使用显式代理模式完成链路闭环。
	r.logger.Info("redirector started in explicit proxy mode",
		zap.String("proxyBind", proxyBind),
		zap.Strings("processFilters", req.ProcessFilters),
	)
	return nil
}

func (r *Redirector) Stop() {
	if r.running.CompareAndSwap(true, false) {
		r.logger.Info("redirector stopped")
	}
}
