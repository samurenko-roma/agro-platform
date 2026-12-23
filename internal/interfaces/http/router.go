package http

import (
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/commands/account/auth"
	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

// RouterConfig конфигурация роутера
type RouterConfig struct {
	CommandRouter commands.Router
	QueryRouter   queries.Router
	Uow           uow.UnitOfWork
	JWTService    *jwt.Service
	Logger        *slog.Logger
}

// NewRouter создает новый HTTP роутер
func NewRouter(cfg RouterConfig) http.Handler {
	mux := http.NewServeMux()

	// ========== AUTH ЭНДПОИНТЫ (без CQRS) ==========
	authHandler := auth.NewHandler(cfg.Uow, cfg.JWTService)
	const maxBodyBytes = 1 << 20 // 1 MB

	mux.HandleFunc("POST /auth/register", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			response.WriteValidationError(w, "invalid request body")
			return
		}
		data, err := utils.DecodeJSON[auth.RegisterRequest](body)
		if err != nil {
			response.WriteValidationError(w, err.Error())
			return
		}

		res, err := authHandler.Register(r.Context(), data)
		if err != nil {
			response.WriteValidationError(w, err.Error())
			return
		}
		response.Success(res).WriteJSON(w, http.StatusOK)
	})
	mux.HandleFunc("POST /auth/login", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			response.WriteValidationError(w, "invalid request body")
			return
		}
		data, err := utils.DecodeJSON[auth.LoginRequest](body)
		if err != nil {
			response.WriteValidationError(w, err.Error())
			return
		}

		res, err := authHandler.Login(r.Context(), data)
		if err != nil {
			response.WriteValidationError(w, err.Error())
			return
		}
		response.Success(res).WriteJSON(w, http.StatusOK)
	})
	mux.HandleFunc("POST /auth/refresh", authHandler.Refresh)
	authMiddleware := NewAuthMiddleware(cfg.JWTService)
	// Защищенные эндпоинты (требуют аутентификации)
	mux.Handle("POST /auth/logout", authMiddleware.Authenticate(
		http.HandlerFunc(authHandler.Logout),
	))

	// ========== CQRS ЭНДПОИНТЫ ==========
	// Команды и запросы идут через единый endpoint с аутентификацией

	protectedMux := http.NewServeMux()
	protectedMux.Handle("POST /commands/{name}", CommandByNameEndpoint(cfg.CommandRouter))
	protectedMux.Handle("POST /queries/{name}", QueryByNameEndpoint(cfg.QueryRouter))

	// Применяем middleware для защиты
	protectedHandler := authMiddleware.Authenticate(protectedMux)

	// Монтируем защищенные эндпоинты
	mux.Handle("/api/", http.StripPrefix("/api", protectedHandler))

	mux.Handle("/swagger/", http.StripPrefix("/swagger/", http.FileServer(http.Dir("docs/swagger"))))
	// Опционально: эндпоинт для health check (без аутентификации)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(map[string]string{"status": "ok"}).WriteJSON(w, http.StatusOK)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		response.Success(map[string]string{"status": "ok"}).WriteJSON(w, http.StatusOK)
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		// если Uow умеет Ping — используй; иначе добавь метод
		if err := cfg.Uow.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			response.Error(response.CodeInternal, "not ready").WriteJSON(w, http.StatusServiceUnavailable)
			return
		}
		response.Success(map[string]string{"status": "ready"}).WriteJSON(w, http.StatusOK)
	})
	// Применяем глобальные middleware (логирование, CORS, recovery)
	return withGlobalMiddleware(mux, cfg.Logger)
}

// withGlobalMiddleware применяет глобальные middleware ко всем запросам
func withGlobalMiddleware(next http.Handler, log *slog.Logger) http.Handler {
	// Цепочка middleware (порядок важен!)
	handler := loggingMiddleware(next, log)
	handler = corsMiddleware(handler)
	handler = recoveryMiddleware(handler, log)
	return handler
}

// corsMiddleware добавляет CORS заголовки
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Organization-ID")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// recoveryMiddleware восстанавливается после паники
func recoveryMiddleware(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Error("panic recovered",
					"err", err,
					"path", r.URL.Path,
					"method", r.Method,
					"stack", string(debug.Stack()),
				)
				response.WriteInternalError(w, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// getStatusCodeForError возвращает HTTP статус код по коду ошибки
func getStatusCodeForError(errorCode string) int {
	switch errorCode {
	case response.CodeBadRequest, response.CodeValidation:
		return http.StatusBadRequest
	case response.CodeUnauthorized:
		return http.StatusUnauthorized
	case response.CodeForbidden:
		return http.StatusForbidden
	case response.CodeNotFound:
		return http.StatusNotFound
	case response.CodeConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
