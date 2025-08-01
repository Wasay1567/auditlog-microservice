package audit

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetByUserID(ctx context.Context, user_id string) ([]AuditLogs, error)
	GetByAction(ctx context.Context, action string) ([]AuditLogs, error)
	GetByTimeRange(ctx context.Context, start string, end string) ([]AuditLogs, error)
}

type pgxRepo struct {
	pool *pgxpool.Pool
}

func NewPgxRepo(pool *pgxpool.Pool) Repository {
	return &pgxRepo{pool: pool}
}

func (r *pgxRepo) GetByUserID(ctx context.Context, user_id string) ([]AuditLogs, error) {
	rows, err := r.pool.Query(ctx, "SELECT * FROM audit_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT 10;", user_id)
	if err != nil {
		return nil, errors.New("failed to query logs by user ID: " + err.Error())
	}
	defer rows.Close()

	var logs []AuditLogs
	for rows.Next() {
		var log AuditLogs
		if err := rows.Scan(&log.ID, &log.UserID, &log.EventType, &log.LogPayload, &log.IPAddress, &log.UserAgent, &log.CreatedAt); err != nil {
			return nil, errors.New("failed to scan log: " + err.Error())
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.New("error encountered while iterating over rows: " + err.Error())
	}

	return logs, nil
}

func (r *pgxRepo) GetByAction(ctx context.Context, action string) ([]AuditLogs, error) {
	rows, err := r.pool.Query(ctx, "SELECT * FROM audit_logs WHERE event_type = $1 ORDER BY created_at DESC LIMIT 10;", action)
	if err != nil {
		return nil, errors.New("failed to query logs by action: " + err.Error())
	}
	defer rows.Close()

	var logs []AuditLogs
	for rows.Next() {
		var log AuditLogs
		if err := rows.Scan(&log.ID, &log.UserID, &log.EventType, &log.LogPayload, &log.IPAddress, &log.UserAgent, &log.CreatedAt); err != nil {
			return nil, errors.New("failed to scan log: " + err.Error())
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.New("error encountered while iterating over rows: " + err.Error())
	}

	return logs, nil
}

func (r *pgxRepo) GetByTimeRange(ctx context.Context, start string, end string) ([]AuditLogs, error) {
	rows, err := r.pool.Query(ctx, "SELECT * FROM audit_logs WHERE created_at BETWEEN $1 AND $2 ORDER BY created_at DESC LIMIT 10;", start, end)
	if err != nil {
		return nil, errors.New("failed to query logs by time range: " + err.Error())
	}
	defer rows.Close()

	var logs []AuditLogs
	for rows.Next() {
		var log AuditLogs
		if err := rows.Scan(&log.ID, &log.UserID, &log.EventType, &log.LogPayload, &log.IPAddress, &log.UserAgent, &log.CreatedAt); err != nil {
			return nil, errors.New("failed to scan log: " + err.Error())
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.New("error encountered while iterating over rows: " + err.Error())
	}

	return logs, nil
}
