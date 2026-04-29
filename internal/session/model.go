package session

import "time"

type EventType string

const (
	EventRequest  EventType = "request"
	EventResponse EventType = "response"
	EventError    EventType = "error"
)

type Event struct {
	Type        EventType         `json:"type"`
	StreamKey   string            `json:"streamKey"`
	Connection  string            `json:"connection"`
	Timestamp   time.Time         `json:"timestamp"`
	PID         int               `json:"pid"`
	ProcessName string            `json:"processName"`
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	Host        string            `json:"host"`
	StatusCode  int               `json:"statusCode"`
	ReqHeaders  map[string]string `json:"requestHeaders"`
	ResHeaders  map[string]string `json:"responseHeaders"`
	ReqBody     []byte            `json:"requestBody"`
	ResBody     []byte            `json:"responseBody"`
	ErrMsg      string            `json:"errorMessage"`
	LatencyMS   int64             `json:"latencyMs"`
	Meta        map[string]any    `json:"meta"`
}

type AggregatedSession struct {
	ID          string            `json:"id"`
	StreamKey   string            `json:"streamKey"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	PID         int               `json:"pid"`
	ProcessName string            `json:"processName"`
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	Host        string            `json:"host"`
	StatusCode  int               `json:"statusCode"`
	ReqHeaders  map[string]string `json:"requestHeaders"`
	ResHeaders  map[string]string `json:"responseHeaders"`
	ReqBody     []byte            `json:"requestBody"`
	ResBody     []byte            `json:"responseBody"`
	LatencyMS   int64             `json:"latencyMs"`
	Error       string            `json:"error"`
}
