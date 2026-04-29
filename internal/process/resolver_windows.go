//go:build windows

package process

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Metadata struct {
	PID         int
	ProcessName string
}

type Resolver struct {
	mu       sync.RWMutex
	cache    map[string]Metadata
	interval time.Duration
}

func NewResolver(interval time.Duration) *Resolver {
	return &Resolver{
		cache:    make(map[string]Metadata),
		interval: interval,
	}
}

func (r *Resolver) Start(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	r.refresh()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.refresh()
		}
	}
}

func (r *Resolver) ResolveByLocalAddr(localAddr string) Metadata {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.cache[localAddr]
}

func (r *Resolver) refresh() {
	output, err := exec.Command("netstat", "-ano", "-p", "tcp").CombinedOutput() //nolint:gosec
	if err != nil {
		return
	}

	lines := strings.Split(string(output), "\n")
	next := make(map[string]Metadata)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "TCP") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		local := normalizeAddr(fields[1])
		pid, err := strconv.Atoi(fields[len(fields)-1])
		if err != nil {
			continue
		}
		name := processName(pid)
		next[local] = Metadata{PID: pid, ProcessName: name}
	}
	r.mu.Lock()
	r.cache = next
	r.mu.Unlock()
}

func normalizeAddr(raw string) string {
	parts := strings.Split(raw, ":")
	if len(parts) < 2 {
		return raw
	}
	port := parts[len(parts)-1]
	host := strings.Join(parts[:len(parts)-1], ":")
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Sprintf("%s:%s", host, port)
	}
	return net.JoinHostPort(ip.String(), port)
}

func processName(pid int) string {
	out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH").CombinedOutput() //nolint:gosec
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(out))
	if line == "" || strings.Contains(line, "No tasks are running") {
		return ""
	}
	line = strings.Trim(line, "\"")
	parts := strings.Split(line, "\",\"")
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

var ErrUnsupported = errors.New("process resolver unsupported")
