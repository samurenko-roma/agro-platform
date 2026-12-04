package eventhandlers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

// Handlers собирает ВСЕ handler'ы приложения в один map.
// Добавил новый модуль (operations, inventory) — добавь сюда его handler'ы.
// main.go НЕ трогаешь — он запускает один consumer с этим map.
func Handlers(u uow.UnitOfWork) event.Handlers {
	all := make(event.Handlers)

	// batch → ProductionUnit
	merge(all, BatchHandlers(u))
	merge(all, IamHandlers(u))

	// operations → Task / OperationEvent / Timeline (когда появятся)
	// merge(all, OperationsHandlers(u))

	// inventory → StockItem (когда появятся)
	// merge(all, InventoryHandlers(u))

	return all
}

// merge добавляет handler'ы из src в dst. Один event_type — несколько
// handler'ов (append), не перезапись.
func merge(dst, src event.Handlers) {
	for k, hs := range src {
		dst[k] = append(dst[k], hs...)
	}
}
