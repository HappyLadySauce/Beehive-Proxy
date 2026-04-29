package capture

import "time"

type StartCaptureRequest struct {
	ProcessFilters []string `json:"processFilters"`
	HostFilters    []string `json:"hostFilters"`
	Ports          []int    `json:"ports"`
	DecryptHTTPS   bool     `json:"decryptHttps"`
	MaxBodyBytes   int64    `json:"maxBodyBytes"`
}

type StartCaptureResponse struct {
	CaptureID string    `json:"captureId"`
	StartedAt time.Time `json:"startedAt"`
}

type StopCaptureRequest struct {
	CaptureID string `json:"captureId"`
}

type SessionQuery struct {
	PID        int       `json:"pid"`
	AppName    string    `json:"appName"`
	Host       string    `json:"host"`
	StatusCode int       `json:"statusCode"`
	Keyword    string    `json:"keyword"`
	FromTS     time.Time `json:"fromTs"`
	ToTS       time.Time `json:"toTs"`
	Page       int       `json:"page"`
	PageSize   int       `json:"pageSize"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

const (
	ErrInvalidRequest = "INVALID_REQUEST"
	ErrCaptureBusy    = "CAPTURE_ALREADY_RUNNING"
	ErrCaptureMissing = "CAPTURE_NOT_FOUND"
	ErrInternal       = "INTERNAL_ERROR"
)
