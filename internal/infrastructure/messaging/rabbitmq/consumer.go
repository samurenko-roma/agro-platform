package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

type Handler func(ctx context.Context, e event.DomainEvent) error

type Consumer struct {
	conn *amqp.Connection
	ch   *amqp.Channel
	log  *slog.Logger
}

func NewConsumer(url, queueName string, log *slog.Logger) (*Consumer, error) {
	log = log.With("component", "rabbitmq-consumer", "queue", queueName)

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Error("rabbitmq consumer: dial failed", "error", err)
		return nil, fmt.Errorf("rabbitmq consumer dial: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		log.Error("rabbitmq consumer: channel failed", "error", err)
		_ = conn.Close()
		return nil, fmt.Errorf("rabbitmq consumer channel: %w", err)
	}
	if err := ch.ExchangeDeclare(exchangeName, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("consumer exchange declare: %w", err)
	}
	q, err := ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("queue declare: %w", err)
	}
	// подписка на все события (routing key = event_type)
	if err := ch.QueueBind(q.Name, "#", exchangeName, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("queue bind: %w", err)
	}
	return &Consumer{conn: conn, ch: ch, log: log}, nil
}

func (c *Consumer) QueueName() string { return "" } // опционально

func (c *Consumer) Run(ctx context.Context, queueName string, handler Handler) error {
	deliveries, err := c.ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}
	c.log.Info("rabbitmq consumer: started")
	for {
		select {
		case <-ctx.Done():
			c.log.Info("rabbitmq consumer: stopping")
			return nil
		case d, ok := <-deliveries:
			if !ok {
				return nil
			}
			e, ok := event.NewFromType(d.RoutingKey)
			if !ok {
				c.log.Error("rabbitmq consumer: unknown event type", "routing_key", d.RoutingKey)
				_ = d.Nack(false, false)
				continue
			}
			if err := json.Unmarshal(d.Body, e); err != nil {
				c.log.Error("rabbitmq consumer: unmarshal failed",
					"routing_key", d.RoutingKey, "error", err)
				_ = d.Nack(false, false)
				continue
			}
			if err := handler(ctx, e); err != nil {
				c.log.Warn("rabbitmq consumer: handler failed",
					"routing_key", d.RoutingKey, "error", err)
				_ = d.Nack(false, true) // requeue
				continue
			}
			_ = d.Ack(false)
		}
	}
}

func (c *Consumer) Close() error {
	if c.ch != nil {
		_ = c.ch.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
