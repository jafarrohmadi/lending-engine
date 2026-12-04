// Package idempotency stores the outcome of mutating requests in PostgreSQL.
package idempotency

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/crediq/core/api/middleware"
	"github.com/jmoiron/sqlx"
)

const (
	stateInProgress = "IN_PROGRESS"
	stateCompleted  = "COMPLETED"

	// A claim that has been IN_PROGRESS longer than this is treated as abandoned (the process
	// died mid-request) and may be taken over.
	defaultStaleAfter = 5 * time.Minute
)

// PostgresStore implements middleware.IdempotencyStore.
type PostgresStore struct {
	db         *sqlx.DB
	staleAfter time.Duration
}

func NewPostgresStore(db *sqlx.DB) *PostgresStore {
	return &PostgresStore{db: db, staleAfter: defaultStaleAfter}
}

// Claim records the key if it is new. The insert is the atomic step: of any number of
// concurrent callers with the same key, exactly one inserts the row and gets ClaimAcquired.
func (s *PostgresStore) Claim(ctx context.Context, companyID, key, requestHash, method, path string) (middleware.IdempotencyOutcome, *middleware.IdempotencyRecord, error) {
	// A competing Release can delete the row between our failed insert and our read. Retry a
	// few times; each pass either inserts, or reads a row that exists.
	for attempt := 0; attempt < 3; attempt++ {
		res, err := s.db.ExecContext(ctx, `
			INSERT INTO idempotency_keys (company_id, idem_key, request_hash, method, path, state)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (company_id, idem_key) DO NOTHING`,
			companyID, key, requestHash, method, path, stateInProgress)
		if err != nil {
			return 0, nil, err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			return middleware.ClaimAcquired, nil, nil
		}

		var row struct {
			RequestHash string         `db:"request_hash"`
			State       string         `db:"state"`
			Status      sql.NullInt64  `db:"response_status"`
			Body        []byte         `db:"response_body"`
			ContentType sql.NullString `db:"response_content_type"`
			Age         float64        `db:"age_seconds"`
		}
		err = s.db.GetContext(ctx, &row, `
			SELECT request_hash, state, response_status, response_body, response_content_type,
			       EXTRACT(EPOCH FROM (now() - created_at)) AS age_seconds
			FROM idempotency_keys WHERE company_id = $1 AND idem_key = $2`, companyID, key)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, nil, err
		}

		if row.RequestHash != requestHash {
			return middleware.ClaimMismatch, nil, nil
		}
		if row.State == stateCompleted {
			return middleware.ClaimReplay, &middleware.IdempotencyRecord{
				ResponseStatus: int(row.Status.Int64),
				ResponseBody:   row.Body,
				ContentType:    row.ContentType.String,
			}, nil
		}

		// IN_PROGRESS. If it is old, the process that held it is gone: take it over. The
		// conditional update makes the takeover atomic as well.
		if time.Duration(row.Age*float64(time.Second)) > s.staleAfter {
			res, err := s.db.ExecContext(ctx, `
				UPDATE idempotency_keys SET created_at = now()
				WHERE company_id = $1 AND idem_key = $2 AND state = $3 AND request_hash = $4
				  AND created_at < now() - ($5 * interval '1 second')`,
				companyID, key, stateInProgress, requestHash, s.staleAfter.Seconds())
			if err != nil {
				return 0, nil, err
			}
			if n, _ := res.RowsAffected(); n == 1 {
				return middleware.ClaimAcquired, nil, nil
			}
		}
		return middleware.ClaimInProgress, nil, nil
	}
	return middleware.ClaimInProgress, nil, nil
}

func (s *PostgresStore) Complete(ctx context.Context, companyID, key string, status int, body []byte, contentType string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE idempotency_keys
		SET state = $3, response_status = $4, response_body = $5, response_content_type = $6, completed_at = now()
		WHERE company_id = $1 AND idem_key = $2`,
		companyID, key, stateCompleted, status, body, contentType)
	return err
}

func (s *PostgresStore) Release(ctx context.Context, companyID, key string) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM idempotency_keys WHERE company_id = $1 AND idem_key = $2 AND state = $3`,
		companyID, key, stateInProgress)
	return err
}

// DeleteOlderThan removes finished keys older than age. Returns how many were removed.
func (s *PostgresStore) DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		DELETE FROM idempotency_keys WHERE created_at < now() - ($1 * interval '1 second')`, age.Seconds())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
