package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

const exchangeName = "agro.events" // topic exchange

type Publisher struct {
	conn *amqp.Connection
	ch   *amqp.Channel
	log  *slog.Logger
}

func NewPublisher(url string, log *slog.Logger) (*Publisher, error) {
	log = log.With("component", "rabbitmq")

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Error("rabbitmq: dial failed", "url", url, "error", err)
		return nil, fmt.Errorf("rabbitmq dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Error("rabbitmq: open channel failed", "error", err)
		_ = conn.Close()
		return nil, fmt.Errorf("rabbitmq channel: %w", err)
	}

	if err := ch.ExchangeDeclare(
		exchangeName, "topic", true, false, false, false, nil,
	); err != nil {
		log.Error("rabbitmq: exchange declare failed",
			"exchange", exchangeName, "error", err)
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("exchange declare: %w", err)
	}

	if err := ch.Confirm(false); err != nil {
		log.Error("rabbitmq: confirm mode failed", "error", err)
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("confirm mode: %w", err)
	}

	log.Info("rabbitmq: publisher ready", "exchange", exchangeName)
	return &Publisher{conn: conn, ch: ch, log: log}, nil
}

func (p *Publisher) Publish(ctx context.Context, events []event.DomainEvent) error {
	for _, e := range events {
		body, err := json.Marshal(e)
		if err != nil {
			p.log.Error("rabbitmq: marshal failed",
				"event_type", e.EventType(), "event_id", e.EventID().String(), "error", err)
			return fmt.Errorf("marshal event %s: %w", e.EventType(), err)
		}

		confirm, err := p.ch.PublishWithDeferredConfirmWithContext(
			ctx,
			exchangeName,
			e.EventType(),
			false, false,
			amqp.Publishing{
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				MessageId:    e.EventID().String(),
				Timestamp:    e.OccurredAt(),
				Body:         body,
			},
		)
		if err != nil {
			p.log.Error("rabbitmq: publish failed",
				"event_type", e.EventType(), "event_id", e.EventID().String(), "error", err)
			return fmt.Errorf("publish %s: %w", e.EventType(), err)
		}

		if !confirm.Wait() {
			p.log.Error("rabbitmq: publish not confirmed",
				"event_type", e.EventType(), "event_id", e.EventID().String())
			return fmt.Errorf("publish %s: not confirmed by broker", e.EventType())
		}

		p.log.Debug("rabbitmq: published",
			"event_type", e.EventType(), "event_id", e.EventID().String())
	}
	return nil
}

func (p *Publisher) Close() error {
	p.log.Info("rabbitmq: closing publisher")
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

var _ outbox.Publisher = (*Publisher)(nil)
