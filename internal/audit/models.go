package audit

import (
	"time"
)

type AuditLogs struct {
	ID         string            `json:"id"`
	UserID     string            `json:"user_id"`
	EventType  string            `json:"event_type"`
	LogPayload map[string]string `json:"log_payload"`
	IPAddress  string            `json:"ip_address"`
	UserAgent  string            `json:"useragent"`
	CreatedAt  time.Time         `json:"created_at"`
}
