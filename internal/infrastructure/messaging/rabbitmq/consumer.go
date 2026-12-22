package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	"github.com/samurenkoroma/agro-platform/internal/shared/config"
)

type Consumer struct {
	conn       *amqp.Connection
	ch         *amqp.Channel
	queueName  string
	retryName  string
	dlqName    string
	exchange   string
	maxRetries int
	log        *slog.Logger
}

func NewConsumer(conf config.RabbitMQConfig, queueName string, bindKeys []string, log *slog.Logger) (*Consumer, error) {
	queueName = fmt.Sprintf("%s%s", conf.Prefix, queueName)
	retryName := queueName + ".retry"
	dlqName := queueName + ".dlq"
	dlxName := conf.ExchangeName + ".dlx"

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
	if conf.Prefetch <= 0 {
		conf.Prefetch = 1
	}
	if conf.MaxRetries <= 0 {
		conf.MaxRetries = 5
	}
	if conf.RetryDelay <= 0 {
		conf.RetryDelay = 5 * time.Second
	}

	// Qos: не отдавать consumer'у больше N неподтверждённых сообщений.
	if err := ch.Qos(conf.Prefetch, 0, false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("consumer qos: %w", err)
	}

	// Основной exchange.
	if err := ch.ExchangeDeclare(conf.ExchangeName, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("consumer exchange declare: %w", err)
	}

	// DLX (dead-letter exchange) — topic, чтобы сохранять оригинальный routing key.
	if err := ch.ExchangeDeclare(dlxName, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("dlx declare: %w", err)
	}

	// Основная очередь: при reject/nack без requeue — уходит в DLX.
	q, err := ch.QueueDeclare(queueName, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": dlxName,
	})
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("queue declare: %w", err)
	}

	// Retry-очередь: TTL, после истечения — обратно в основной exchange
	// с оригинальным routing key (RabbitMQ восстанавливает его из x-death).
	retryQ, err := ch.QueueDeclare(retryName, true, false, false, false, amqp.Table{
		"x-message-ttl":          int32(conf.RetryDelay.Milliseconds()),
		"x-dead-letter-exchange": conf.ExchangeName,
	})
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("retry queue declare: %w", err)
	}

	// Retry ловит всё из DLX.
	if err := ch.QueueBind(retryQ.Name, "#", dlxName, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("retry queue bind: %w", err)
	}

	// DLQ — обычная очередь, публикуем в неё явно (через default exchange).
	if _, err := ch.QueueDeclare(dlqName, true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("dlq declare: %w", err)
	}

	// Биндинги основного exchange → main queue.
	for _, key := range bindKeys {
		if err := ch.QueueBind(q.Name, key, conf.ExchangeName, false, nil); err != nil {
			_ = ch.Close()
			_ = conn.Close()
			return nil, fmt.Errorf("queue bind %q: %w", key, err)
		}
	}

	log.Info("rabbitmq consumer: ready",
		"retry", retryName, "dlq", dlqName, "max_retries", conf.MaxRetries)
	return &Consumer{
		conn:       conn,
		ch:         ch,
		queueName:  queueName,
		retryName:  retryName,
		dlqName:    dlqName,
		exchange:   conf.ExchangeName,
		maxRetries: conf.MaxRetries,
		log:        log,
	}, nil
}

func (c *Consumer) QueueName() string { return c.queueName }

// Run — запускает consumer. Для каждого события вызывает ВСЕ handler'ы
// из списка (порядок — как в слайсе). Если один упал — Nack без requeue,
// сообщение уходит в DLX → retry (TTL) → обратно в main. После исчерпания
// maxRetries — в DLQ.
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
			c.handle(ctx, d, handlers)
		}
	}
}

func (c *Consumer) handle(ctx context.Context, d amqp.Delivery, handlers event.Handlers) {
	// Считаем, сколько раз сообщение уже ретраилось (через retry-очередь).
	attempts := deathCount(d.Headers)
	if attempts >= c.maxRetries {
		c.log.Error("rabbitmq consumer: max retries exceeded, moving to dlq",
			"routing_key", d.RoutingKey, "message_id", d.MessageId, "attempts", attempts)
		if err := c.publishToDLQ(d); err != nil {
			// Не смогли положить в DLQ — возвращаем в очередь, чтобы не потерять.
			c.log.Error("rabbitmq consumer: publish to dlq failed, requeue",
				"routing_key", d.RoutingKey, "message_id", d.MessageId, "error", err)
			_ = d.Nack(false, true)
			return
		}
		_ = d.Ack(false)
		return
	}

	e, ok := event.NewFromType(d.RoutingKey)
	if !ok {
		c.log.Error("rabbitmq consumer: unknown event type",
			"routing_key", d.RoutingKey, "message_id", d.MessageId)
		_ = d.Nack(false, false) // → DLX → retry → ... → DLQ
		return
	}

	if err := json.Unmarshal(d.Body, e); err != nil {
		c.log.Error("rabbitmq consumer: unmarshal failed",
			"routing_key", d.RoutingKey, "message_id", d.MessageId, "error", err)
		_ = d.Nack(false, false)
		return
	}

	hList, ok := handlers[d.RoutingKey]
	if !ok || len(hList) == 0 {
		c.log.Debug("rabbitmq consumer: no handlers", "routing_key", d.RoutingKey)
		_ = d.Ack(false)
		return
	}

	for _, h := range hList {
		if err := h(ctx, e); err != nil {
			c.log.Warn("rabbitmq consumer: handler failed",
				"routing_key", d.RoutingKey, "message_id", d.MessageId,
				"attempts", attempts, "error", err)
			_ = d.Nack(false, false) // → DLX → retry (TTL) → обратно в main
			return
		}
	}
	_ = d.Ack(false)
}

func (c *Consumer) publishToDLQ(d amqp.Delivery) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return c.ch.PublishWithContext(ctx, "", c.dlqName, false, false, amqp.Publishing{
		ContentType:  d.ContentType,
		MessageId:    d.MessageId,
		Timestamp:    d.Timestamp,
		Headers:      d.Headers,
		Body:         d.Body,
		DeliveryMode: amqp.Persistent,
	})
}

// deathCount считает, сколько раз сообщение проходило через retry-очередь.
// RabbitMQ при dead-lettering добавляет запись в x-death с reason="rejected"
// и queue=<retry queue>. Суммируем count по таким записям.
func deathCount(headers amqp.Table) int {
	raw, ok := headers["x-death"]
	if !ok {
		return 0
	}
	list, ok := raw.([]interface{})
	if !ok {
		return 0
	}
	count := 0
	for _, item := range list {
		m, ok := item.(amqp.Table)
		if !ok {
			continue
		}
		q, _ := m["queue"].(string)
		if !strings.HasSuffix(q, ".retry") {
			continue
		}
		if n, ok := m["count"].(int64); ok {
			count += int(n)
		}
	}
	return count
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
