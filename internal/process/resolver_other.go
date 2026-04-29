//go:build !windows

package process

import (
	"context"
	"time"
)

type Metadata struct {
	PID         int
	ProcessName string
}

type Resolver struct{}

func NewResolver(_ time.Duration) *Resolver {
	return &Resolver{}
}

func (r *Resolver) Start(_ context.Context) {}

func (r *Resolver) ResolveByLocalAddr(_ string) Metadata {
	return Metadata{}
}
