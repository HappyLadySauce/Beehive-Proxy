package session

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Assembler struct {
	mu       sync.Mutex
	ttl      time.Duration
	byStream map[string]*AggregatedSession
	maskSet  map[string]struct{}
	maxBody  int64
	onFlush  func(AggregatedSession)
}

func NewAssembler(ttl time.Duration, maxBody int64, maskHeaders []string, onFlush func(AggregatedSession)) *Assembler {
	maskSet := make(map[string]struct{}, len(maskHeaders))
	for _, k := range maskHeaders {
		maskSet[k] = struct{}{}
	}
	return &Assembler{
		ttl:      ttl,
		byStream: make(map[string]*AggregatedSession),
		maskSet:  maskSet,
		maxBody:  maxBody,
		onFlush:  onFlush,
	}
}

func (a *Assembler) Ingest(event Event) {
	a.mu.Lock()
	defer a.mu.Unlock()

	now := time.Now()
	s, exists := a.byStream[event.StreamKey]
	if !exists {
		s = &AggregatedSession{
			ID:        uuid.NewString(),
			StreamKey: event.StreamKey,
			CreatedAt: now,
		}
		a.byStream[event.StreamKey] = s
	}
	s.UpdatedAt = now
	s.PID = event.PID
	s.ProcessName = event.ProcessName
	if event.Host != "" {
		s.Host = event.Host
	}
	if event.Method != "" {
		s.Method = event.Method
	}
	if event.URL != "" {
		s.URL = event.URL
	}
	if event.StatusCode > 0 {
		s.StatusCode = event.StatusCode
	}
	if event.LatencyMS > 0 {
		s.LatencyMS = event.LatencyMS
	}
	if event.ErrMsg != "" {
		s.Error = event.ErrMsg
	}
	if len(event.ReqHeaders) > 0 {
		s.ReqHeaders = a.mask(event.ReqHeaders)
	}
	if len(event.ResHeaders) > 0 {
		s.ResHeaders = a.mask(event.ResHeaders)
	}
	if len(event.ReqBody) > 0 {
		s.ReqBody = truncate(event.ReqBody, a.maxBody)
	}
	if len(event.ResBody) > 0 {
		s.ResBody = truncate(event.ResBody, a.maxBody)
	}

	if event.Type == EventResponse || event.Type == EventError {
		copyValue := *s
		delete(a.byStream, event.StreamKey)
		a.onFlush(copyValue)
	}
}

func (a *Assembler) ReapExpired() {
	a.mu.Lock()
	defer a.mu.Unlock()

	now := time.Now()
	for key, s := range a.byStream {
		if now.Sub(s.UpdatedAt) < a.ttl {
			continue
		}
		copyValue := *s
		delete(a.byStream, key)
		a.onFlush(copyValue)
	}
}

func (a *Assembler) mask(headers map[string]string) map[string]string {
	if len(headers) == 0 {
		return nil
	}
	cloned := make(map[string]string, len(headers))
	for k, v := range headers {
		if _, ok := a.maskSet[toLower(k)]; ok {
			cloned[k] = "***"
			continue
		}
		cloned[k] = v
	}
	return cloned
}

func toLower(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			out = append(out, r+32)
		} else {
			out = append(out, r)
		}
	}
	return string(out)
}

func truncate(data []byte, max int64) []byte {
	if max <= 0 || int64(len(data)) <= max {
		return data
	}
	return data[:max]
}
