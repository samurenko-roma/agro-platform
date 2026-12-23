package providers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	inmemory "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/inmemory/operations"
	postgres "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/operations"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type operationsProvider struct {
	db         uow.DB
	inMemory   bool
	tasks      domain.TaskRepository
	operations domain.OperationRepository
	timelines  domain.TimelineRepository
}

func NewOperationsProvider(db uow.DB, inMemory bool) repository.RepositoryProvider {
	return &operationsProvider{db: db, inMemory: inMemory}
}

func (p *operationsProvider) ProviderName() string { return "operations" }

func (p *operationsProvider) Tasks() domain.TaskRepository {
	if p.tasks == nil {
		if p.inMemory {
			p.tasks = inmemory.NewTaskRepository()
		} else {
			p.tasks = postgres.NewTaskRepository(p.db)
		}
	}
	return p.tasks
}

func (p *operationsProvider) Operations() domain.OperationRepository {
	if p.operations == nil {
		if p.inMemory {
			p.operations = inmemory.NewOperationRepository()
		} else {
			p.operations = postgres.NewOperationRepository(p.db)
		}
	}
	return p.operations
}

func (p *operationsProvider) Timelines() domain.TimelineRepository {
	if p.timelines == nil {
		if p.inMemory {
			p.timelines = inmemory.NewTimelineRepository()
		} else {
			p.timelines = postgres.NewTimelineRepository(p.db)
		}
	}
	return p.timelines
}

var _ domain.OperationsProvider = (*operationsProvider)(nil)
