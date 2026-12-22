package providers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	operations "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/operations"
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
		p.tasks = operations.NewTaskRepository(p.db)
	}
	return p.tasks
}

func (p *operationsProvider) Operations() domain.OperationRepository {
	if p.operations == nil {
		p.operations = operations.NewOperationRepository(p.db)
	}
	return p.operations
}

func (p *operationsProvider) Timelines() domain.TimelineRepository {
	if p.timelines == nil {
		p.timelines = operations.NewTimelineRepository(p.db)
	}
	return p.timelines
}

var _ domain.OperationsProvider = (*operationsProvider)(nil)
