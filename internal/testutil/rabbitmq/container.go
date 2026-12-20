//go:build integration

package rabbitmqtest

import (
	"context"
	"fmt"
	"testing"
	"time"

	configs "github.com/samurenkoroma/agro-platform/internal/shared/config"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func NewTestRabbitMQ(t *testing.T) configs.RabbitMQConfig {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "rabbitmq:3.13-alpine",
		ExposedPorts: []string{"5672/tcp"},
		Env: map[string]string{
			"RABBITMQ_DEFAULT_USER": "agro",
			"RABBITMQ_DEFAULT_PASS": "agro123",
		},
		WaitingFor: wait.ForAll(
			wait.ForLog("Server startup complete"),
			wait.ForListeningPort("5672/tcp"),
		).WithStartupTimeout(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("container host: %v", err)
	}
	port, err := container.MappedPort(ctx, "5672")
	if err != nil {
		t.Fatalf("container port: %v", err)
	}

	//conf := configs.LoadConfig()
	url := fmt.Sprintf("amqp://agro:agro123@%s:%s/", host, port.Port())

	//pool, err := db.NewPool(ctx, conf.Db)
	//if err != nil {
	//	t.Fatalf("create pool: %v", err)
	//}
	//t.Cleanup(pool.Close)
	//
	//if err := waitForPing(ctx, pool); err != nil {
	//	t.Fatalf("ping: %v", err)
	//}

	return configs.RabbitMQConfig{
		URL:          url,
		ExchangeName: "test",
		Prefix:       "test",
	}
}
