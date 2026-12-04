package eventhandlers

import (
	"context"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/user"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

// IamHandlers — handler'ы для событий batch.
// Возвращает map «event_type → []Handler» (event.Handlers).
func IamHandlers(u uow.UnitOfWork) event.Handlers {
	return event.Handlers{
		user.EventChangeOrg: {onChange(u)},
	}
}

func onChange(u uow.UnitOfWork) event.Handler {
	return func(ctx context.Context, e event.DomainEvent) error {
		evt, ok := e.(*user.ChangeOrganization)
		if !ok {
			return fmt.Errorf("unexpected event type: %T", e)
		}
		logger.FromContext(context.Background()).With("test", evt.OrgId)
		return nil
	}

}
