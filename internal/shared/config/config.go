package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Db     DbConfig
	Auth   AuthConfig
	Server ServerConfig
	Logger LoggerConfig
	Redis  RedisConfig
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type AuthConfig struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	Issuer     string
}

type ServerConfig struct {
	ApiPort    string
	ApiHost    string
	StorageDir string
}

type LoggerConfig struct {
	Level string // debug | info | warn | error
}

type DbConfig struct {
	Dsn    string
	Logger int
}

// LoadEnv загружает .env-файлы с учётом окружения.
// Порядок (последний перезаписывает предыдущий):
//  1. .env                  — базовые настройки (в git)
//  2. .env.<env>            — настройки окружения (development/test/production)
//  3. .env.local            — локальные переопределения (в .gitignore)
//  4. .env.<env>.local      — локальные переопределения для окружения
//
// Окружение берётся из APP_ENV (по умолчанию "development").
// Для test — .env.local и .env.<env>.local НЕ загружаются (предсказуемость).
//
// godotenv.Load НЕ перезаписывает уже установленные переменные,
// поэтому файлы, загруженные позже, имеют более высокий приоритет.
func LoadEnv() (string, error) {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	files := []string{
		".env",
		".env." + env,
	}
	if env != "test" {
		files = append(files,
			".env.local",
			".env."+env+".local",
		)
	}

	for _, file := range files {
		if _, err := os.Stat(file); err != nil {
			continue
		}
		var loadErr error
		if strings.HasSuffix(file, ".local") {
			loadErr = godotenv.Overload(file) // локальные перезаписывают
		} else {
			loadErr = godotenv.Load(file) // базовые не трогают системные
		}
		if loadErr != nil {
			return env, fmt.Errorf("load %s: %w", file, loadErr)
		}
	}

	return env, nil
}

// LoadConfig загружает .env (по окружениям) и читает конфиг.
func LoadConfig() *Config {
	if _, err := LoadEnv(); err != nil {
		log.Printf("config: env load warning: %v", err)
	}

	return &Config{
		Db: DbConfig{
			Dsn:    getString("DSN", ""),
			Logger: getInt("DB_LOGGER", 0),
		},
		Auth: AuthConfig{
			Secret:     getString("SECRET_JWT", ""),
			AccessTTL:  time.Duration(getInt("JWT_ACCESS_TTL", 1)) * time.Hour,
			RefreshTTL: time.Duration(getInt("JWT_REFRESH_TTL", 168)) * time.Hour, // 7 дней
			Issuer:     getString("ISSUER_JWT", "agro-platform"),
		},
		Server: ServerConfig{
			ApiPort:    getString("API_PORT", ":8080"),
			ApiHost:    getString("API_HOST", "localhost"),
			StorageDir: getString("STORAGE_DIR", "/mnt"),
		},
		Logger: LoggerConfig{
			Level: getString("LOG_LEVEL", "info"),
		},
		Redis: RedisConfig{
			Host:     getString("REDIS_HOST", "localhost"),
			Port:     getInt("REDIS_PORT", 6379),
			Password: getString("REDIS_PASSWORD", ""),
			DB:       getInt("REDIS_DB", 0),
		},
	}
}

func getString(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	result, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return defaultValue
	}
	return result
}

func getBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	result, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return defaultValue
	}
	return result
}

func (c *Config) Validate() error {
	if c.Db.Dsn == "" {
		return errors.New("DSN is required")
	}
	if c.Auth.Secret == "" {
		return errors.New("SECRET_JWT is required")
	}
	if len(c.Auth.Secret) < 32 {
		return errors.New("SECRET_JWT must be at least 32 bytes")
	}
	if c.Auth.AccessTTL <= 0 {
		return errors.New("JWT_ACCESS_TTL must be positive")
	}
	if c.Auth.RefreshTTL <= 0 {
		return errors.New("JWT_REFRESH_TTL must be positive")
	}
	return nil
}
