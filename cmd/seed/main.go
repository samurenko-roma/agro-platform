package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/lib/pq"
	cmd "github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/cultivated_item"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	unitOfWork "github.com/samurenkoroma/agro-platform/internal/application/uow"
	cultivateditem "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	configs "github.com/samurenkoroma/agro-platform/internal/shared/config"
	"github.com/samurenkoroma/agro-platform/pkg/db"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

var (
	dataDir = flag.String("data", "./data", "Path to seed data directory")
	dryRun  = flag.Bool("dry-run", false, "Dry run mode - only validate, don't insert")
	module  = flag.String("module", "all", "Module to seed (crop, farm, growing, all)")
)

type seedData struct {
	Crops []struct {
		Name     string          `json:"name"`
		Category string          `json:"category"`
		Family   string          `json:"family"`
		Agronomy json.RawMessage `json:"agronomy"`
	} `json:"crops"`
}

func main() {
	flag.Parse()

	// Загружаем конфигурацию
	cfg := configs.LoadConfig()

	// Подключаемся к БД
	pool, err := db.NewPool(context.Background(), cfg.Db)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()
	outboxFactory := func(db unitOfWork.DB) outbox.Writer {
		return postgres.NewOutboxRepo(db)
	}
	uow := postgres.NewUnitOfWork(pool, outboxFactory, false, logger.New(cfg.Logger, nil))
	data, err := readFile()
	if err != nil {
		log.Fatalf("%v", err)
	}

	var parseData seedData

	if err := json.Unmarshal(data, &parseData); err != nil {
		log.Fatalf("failed to parse seeds.json: %v", err)
	}
	log.Printf("Found %d crop types to seed", len(parseData.Crops))
	switch *module {
	case "all", "crop":
		if err := seedCropTypes(uow, parseData, *dryRun); err != nil {
			log.Fatalf("Failed to seed crop types: %v", err)
		}
	default:
		log.Fatalf("unknown module %q (supported: all, crop)", *module)
	}

	log.Println("Seeding completed successfully!")
}

// // seedCropTypes заливает типы культур из JSON
func seedCropTypes(uow unitOfWork.UnitOfWork, data seedData, dryRun bool) error {
	for _, ct := range data.Crops {
		if dryRun {
			log.Printf("[DRY RUN] Would create: %s (category: %s, perennial: %v)",
				ct.Name, ct.Category, ct.Family)
			continue
		}

		var agronomy cultivateditem.AgronomyProfile
		if len(ct.Agronomy) > 0 {
			if err := json.Unmarshal(ct.Agronomy, &agronomy); err != nil {
				return fmt.Errorf("failed to parse agronomy for %s: %w", ct.Name, err)
			}
		}
		payload := &cmd.CreateItemCommand{
			//GrowingProfile: agronomy,
			Name:     ct.Name,
			Category: ct.Category,
			Family:   ct.Family,
		}

		// Создаём обработчик
		handler := cmd.NewHandler(uow)

		// Выполняем команду
		if _, err := handler.Create(context.Background(), payload); err != nil {
			// Если уже существует — пропускаем
			if errors.Is(err, cmd.ErrItemAlreadyExists) {
				log.Printf("Skipping. CropType '%s' already exists", ct.Name)
				continue
			}
			return fmt.Errorf("failed to create crop type %s: %w", ct.Name, err)
		}

		log.Printf("Created crop type: %s", ct.Name)
	}

	return nil
}

func readFile() ([]byte, error) {
	dataPath := filepath.Join(*dataDir, "seeds.json")
	data, err := os.ReadFile(dataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read seeds.json: %w", err)
	}
	return data, nil
}
