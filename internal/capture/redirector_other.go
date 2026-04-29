//go:build !windows

package capture

import (
	"context"

	"go.uber.org/zap"
)

type Redirector struct{}

func NewRedirector(_ *zap.Logger) *Redirector {
	return &Redirector{}
}

func (r *Redirector) Start(_ context.Context, _ StartCaptureRequest, _ string) error {
	return nil
}

func (r *Redirector) Stop() {}
