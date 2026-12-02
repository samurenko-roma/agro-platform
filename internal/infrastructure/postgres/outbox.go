package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

type outboxRepo struct{ db uow.DB }

func NewOutboxRepo(db uow.DB) *outboxRepo { return &outboxRepo{db: db} }

var _ outbox.Writer = (*outboxRepo)(nil)
var _ outbox.Reader = (*outboxRepo)(nil)

func (r *outboxRepo) Append(ctx context.Context, events []event.DomainEvent) error {
	const q = `
		INSERT INTO system.outbox (id, event_type, aggregate_id, payload, occurred_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	for _, e := range events {
		payload, err := json.Marshal(e)
		if err != nil {
			return fmt.Errorf("marshal event %s: %w", e.EventType(), err)
		}
		if _, err := r.db.Exec(ctx, q,
			e.EventID(), e.EventType(), e.AggregateID(), payload, e.OccurredAt(),
		); err != nil {
			return fmt.Errorf("append event %s: %w", e.EventType(), err)
		}
	}
	return nil
}

func (r *outboxRepo) FetchPending(ctx context.Context, limit int) ([]outbox.Message, error) {
	const q = `
		UPDATE system.outbox
		SET attempts = attempts + 1,
		    next_retry_at = NOW() + INTERVAL '60 seconds'
		WHERE id IN (
			SELECT id FROM system.outbox
			WHERE processed_at IS NULL
			  AND dead_letter_at IS NULL
			  AND next_retry_at <= NOW()
			ORDER BY next_retry_at
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, event_type, aggregate_id, payload, occurred_at, attempts, next_retry_at
	`
	rows, err := r.db.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []outbox.Message
	for rows.Next() {
		var m outbox.Message
		if err := rows.Scan(&m.ID, &m.EventType, &m.AggregateID, &m.Payload,
			&m.OccurredAt, &m.Attempts, &m.NextRetryAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *outboxRepo) MarkProcessed(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE system.outbox SET processed_at = NOW() WHERE id = $1`, id)
	return err
}

func (r *outboxRepo) MarkFailed(ctx context.Context, id string, cause error) error {
	const q = `
		UPDATE system.outbox
		SET last_error = $2,
		    next_retry_at = NOW() + (INTERVAL '1 minute' * (attempts * attempts)),
		    dead_letter_at = CASE WHEN attempts >= 10 THEN NOW() ELSE NULL END
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, q, id, cause.Error())
	return err
}
