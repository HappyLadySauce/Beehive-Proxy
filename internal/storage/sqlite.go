package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/HappyLadySauce/Beehive-Proxy/internal/session"
	_ "modernc.org/sqlite"
)

type SQLite struct {
	db *sql.DB
}

type SessionQuery struct {
	PID        int
	AppName    string
	Host       string
	StatusCode int
	Keyword    string
	FromTS     time.Time
	ToTS       time.Time
	Page       int
	PageSize   int
}

func NewSQLite(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	s := &SQLite{db: db}
	if _, err := db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA busy_timeout=5000;`); err != nil {
		return nil, err
	}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) SaveSession(ctx context.Context, sess session.AggregatedSession) error {
	reqHeaders, _ := json.Marshal(sess.ReqHeaders)
	resHeaders, _ := json.Marshal(sess.ResHeaders)
	_, err := s.db.ExecContext(ctx, `
INSERT INTO sessions (
id, stream_key, created_at, updated_at, pid, process_name, method, url, host, status_code,
request_headers, response_headers, request_body, response_body, latency_ms, error_message
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
updated_at=excluded.updated_at,
status_code=excluded.status_code,
response_headers=excluded.response_headers,
response_body=excluded.response_body,
latency_ms=excluded.latency_ms,
error_message=excluded.error_message;`,
		sess.ID, sess.StreamKey, sess.CreatedAt.UTC(), sess.UpdatedAt.UTC(), sess.PID, sess.ProcessName, sess.Method, sess.URL,
		sess.Host, sess.StatusCode, string(reqHeaders), string(resHeaders), sess.ReqBody, sess.ResBody, sess.LatencyMS, sess.Error,
	)
	return err
}

func (s *SQLite) QuerySessions(ctx context.Context, q SessionQuery) ([]session.AggregatedSession, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 || q.PageSize > 200 {
		q.PageSize = 50
	}
	offset := (q.Page - 1) * q.PageSize

	rows, err := s.db.QueryContext(ctx, `
SELECT id, stream_key, created_at, updated_at, pid, process_name, method, url, host, status_code,
request_headers, response_headers, request_body, response_body, latency_ms, error_message
FROM sessions
WHERE (? = 0 OR pid = ?)
  AND (? = '' OR process_name LIKE ?)
  AND (? = '' OR host LIKE ?)
  AND (? = 0 OR status_code = ?)
  AND (? = '' OR url LIKE ?)
  AND (? = '' OR created_at >= ?)
  AND (? = '' OR created_at <= ?)
ORDER BY updated_at DESC
LIMIT ? OFFSET ?`,
		q.PID, q.PID,
		q.AppName, "%"+q.AppName+"%",
		q.Host, "%"+q.Host+"%",
		q.StatusCode, q.StatusCode,
		q.Keyword, "%"+q.Keyword+"%",
		tsOrEmpty(q.FromTS), q.FromTS.UTC(),
		tsOrEmpty(q.ToTS), q.ToTS.UTC(),
		q.PageSize, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]session.AggregatedSession, 0, q.PageSize)
	for rows.Next() {
		var reqHeaders, resHeaders string
		var item session.AggregatedSession
		if err := rows.Scan(
			&item.ID, &item.StreamKey, &item.CreatedAt, &item.UpdatedAt, &item.PID, &item.ProcessName,
			&item.Method, &item.URL, &item.Host, &item.StatusCode, &reqHeaders, &resHeaders, &item.ReqBody,
			&item.ResBody, &item.LatencyMS, &item.Error,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(reqHeaders), &item.ReqHeaders)
		_ = json.Unmarshal([]byte(resHeaders), &item.ResHeaders)
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *SQLite) GetSessionByID(ctx context.Context, id string) (session.AggregatedSession, error) {
	var reqHeaders, resHeaders string
	var item session.AggregatedSession
	err := s.db.QueryRowContext(ctx, `
SELECT id, stream_key, created_at, updated_at, pid, process_name, method, url, host, status_code,
request_headers, response_headers, request_body, response_body, latency_ms, error_message
FROM sessions WHERE id = ?`, id).Scan(
		&item.ID, &item.StreamKey, &item.CreatedAt, &item.UpdatedAt, &item.PID, &item.ProcessName,
		&item.Method, &item.URL, &item.Host, &item.StatusCode, &reqHeaders, &resHeaders, &item.ReqBody,
		&item.ResBody, &item.LatencyMS, &item.Error,
	)
	if err != nil {
		return session.AggregatedSession{}, err
	}
	_ = json.Unmarshal([]byte(reqHeaders), &item.ReqHeaders)
	_ = json.Unmarshal([]byte(resHeaders), &item.ResHeaders)
	return item, nil
}

func (s *SQLite) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	stream_key TEXT NOT NULL,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	pid INTEGER NOT NULL,
	process_name TEXT NOT NULL,
	method TEXT NOT NULL,
	url TEXT NOT NULL,
	host TEXT NOT NULL,
	status_code INTEGER NOT NULL,
	request_headers TEXT NOT NULL,
	response_headers TEXT NOT NULL,
	request_body BLOB NOT NULL,
	response_body BLOB NOT NULL,
	latency_ms INTEGER NOT NULL,
	error_message TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_updated_at ON sessions(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_pid ON sessions(pid);
CREATE INDEX IF NOT EXISTS idx_sessions_host ON sessions(host);
`)
	return err
}

func tsOrEmpty(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}
