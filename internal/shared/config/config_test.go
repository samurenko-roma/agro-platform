package config_test

import (
	"testing"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/shared/config"
)

func TestValidate_RequiresSecretJWT(t *testing.T) {
	cfg := &config.Config{Db: config.DbConfig{Dsn: "postgres://x"}}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for empty SECRET_JWT")
	}
}

func TestValidate_RejectsShortSecret(t *testing.T) {
	cfg := &config.Config{
		Db:   config.DbConfig{Dsn: "postgres://x"},
		Auth: config.AuthConfig{Secret: "short", AccessTTL: time.Minute, RefreshTTL: time.Hour},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for short SECRET_JWT")
	}
}

func TestValidate_OK(t *testing.T) {
	cfg := &config.Config{
		Db: config.DbConfig{Dsn: "postgres://x"},
		Auth: config.AuthConfig{
			Secret:     "0123456789012345678901234567890123456789",
			AccessTTL:  time.Minute,
			RefreshTTL: time.Hour,
		},
		RabbitMQ: config.RabbitMQConfig{
			URL: "postgres://x",
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}
