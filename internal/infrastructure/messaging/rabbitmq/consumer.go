package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	"github.com/samurenkoroma/agro-platform/internal/shared/config"
)

type Consumer struct {
	conn      *amqp.Connection
	ch        *amqp.Channel
	queueName string
	log       *slog.Logger
}

func NewConsumer(conf config.RabbitMQConfig, queueName string, bindKeys []string, log *slog.Logger) (*Consumer, error) {
	queueName = fmt.Sprintf("%s%s", conf.Prefix, queueName)
	log = log.With("queue", queueName)

	conn, err := amqp.Dial(conf.URL)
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

	if err := ch.ExchangeDeclare(conf.ExchangeName, "topic", true, false, false, false, nil); err != nil {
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

	for _, key := range bindKeys {
		if err := ch.QueueBind(q.Name, key, conf.ExchangeName, false, nil); err != nil {
			_ = ch.Close()
			_ = conn.Close()
			return nil, fmt.Errorf("queue bind %q: %w", key, err)
		}
	}

	log.Info("rabbitmq consumer: ready")
	return &Consumer{conn: conn, ch: ch, queueName: queueName, log: log}, nil
}

func (c *Consumer) QueueName() string { return c.queueName }

// Run — запускает consumer. Для каждого события вызывает ВСЕ handler'ы
// из списка (порядок — как в слайсе). Если один упал — Nack(requeue),
// все handler'ы вызовутся заново (at-least-once → идемпотентность обязательна).
func (c *Consumer) Run(ctx context.Context, handlers event.Handlers) error {
	deliveries, err := c.ch.Consume(c.queueName, "", false, false, false, false, nil)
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
				c.log.Error("rabbitmq consumer: unknown event type",
					"routing_key", d.RoutingKey, "message_id", d.MessageId)
				_ = d.Nack(false, false)
				continue
			}

			if err := json.Unmarshal(d.Body, e); err != nil {
				c.log.Error("rabbitmq consumer: unmarshal failed",
					"routing_key", d.RoutingKey, "message_id", d.MessageId, "error", err)
				_ = d.Nack(false, false)
				continue
			}

			hList, ok := handlers[d.RoutingKey]
			if !ok || len(hList) == 0 {
				c.log.Debug("rabbitmq consumer: no handlers", "routing_key", d.RoutingKey)
				_ = d.Ack(false)
				continue
			}

			failed := false
			for _, h := range hList {
				if err := h(ctx, e); err != nil {
					c.log.Warn("rabbitmq consumer: handler failed",
						"routing_key", d.RoutingKey, "message_id", d.MessageId, "error", err)
					failed = true
					break
				}
			}
			if failed {
				_ = d.Nack(false, true) // requeue — все handler'ы заново
				continue
			}
			_ = d.Ack(false)
		}
	}
}

func (c *Consumer) Close() error {
	c.log.Info("rabbitmq consumer: closing")
	if c.ch != nil {
		_ = c.ch.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
