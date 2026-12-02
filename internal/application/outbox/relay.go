package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

type Relay struct {
	reader    Reader
	publisher Publisher
	interval  time.Duration
	batch     int
}

func NewRelay(reader Reader, publisher Publisher) *Relay {
	return &Relay{reader: reader, publisher: publisher, interval: 5 * time.Second, batch: 100}
}

func (r *Relay) Run(ctx context.Context) {
	log := logger.FromContext(ctx)
	ticker := time.NewTicker(r.interval)
	heartbeat := time.NewTicker(60 * time.Second) // ← раз в минуту
	defer ticker.Stop()
	defer heartbeat.Stop()

	log.Info("outbox relay: started", "interval", r.interval)

	for {
		select {
		case <-ctx.Done():
			log.Info("outbox relay: stopped")
			return
		case <-heartbeat.C:
			// heartbeat: только метрики, без спама в лог
			log.Debug("outbox relay: heartbeat") // Debug — не виден в prod
			// или вообще без лога — только Prometheus gauge
		case <-ticker.C:
			if err := r.processBatch(ctx); err != nil {
				log.Error("outbox relay: batch failed", "error", err)
			}
		}
	}
}

func (r *Relay) processBatch(ctx context.Context) error {
	log := logger.FromContext(ctx)

	msgs, err := r.reader.FetchPending(ctx, r.batch)
	if err != nil {
		return err
	}
	if len(msgs) == 0 {
		return nil // пустой батч — норма, без лога
	}

	log.Info("outbox relay: batch processed", "count", len(msgs))

	success, failed := 0, 0
	for _, m := range msgs {
		e, ok := event.NewFromType(m.EventType)
		if !ok {
			failed++
			log.Error("outbox relay: unknown event type", "event_type", m.EventType, "event_id", m.ID)
			_ = r.reader.MarkFailed(ctx, m.ID, fmt.Errorf("unknown event type %s", m.EventType))
			continue
		}
		if err := json.Unmarshal(m.Payload, e); err != nil {
			failed++
			log.Warn("outbox relay: unmarshal failed",
				"event_type", m.EventType, "event_id", m.ID, "error", err)
			_ = r.reader.MarkFailed(ctx, m.ID, err)
			continue
		}
		if err := r.publisher.Publish(ctx, []event.DomainEvent{e}); err != nil {
			failed++
			log.Warn("outbox relay: publish failed",
				"event_type", m.EventType,
				"event_id", m.ID,
				"error", err,
				"attempts", m.Attempts,
			)
			_ = r.reader.MarkFailed(ctx, m.ID, err)
			continue
		}
		success++
		if err := r.reader.MarkProcessed(ctx, m.ID); err != nil {
			log.Warn("outbox relay: mark processed failed", "event_id", m.ID, "error", err)
		}
	}

	log.Info("outbox relay: batch done", "success", success, "failed", failed)
	return nil
}
