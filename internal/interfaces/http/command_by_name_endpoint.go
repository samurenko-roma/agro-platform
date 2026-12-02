package http

import (
	"io"
	"net/http"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

func CommandByNameEndpoint(router commands.Router) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.FromContext(r.Context())
		name := r.PathValue("name")

		body, err := io.ReadAll(r.Body)
		if err != nil {
			response.WriteValidationError(w, "invalid request body")
			return
		}

		log = log.With("command", name)

		handlerCmd, err := router.ResolveCommandPayload(name, body)
		if err != nil {
			log.Warn("command: failed to resolve", "error", err)
			response.WriteError(w, http.StatusBadRequest, response.CodeBadRequest,
				"failed to decode command: "+err.Error())
			return
		}

		// ← НОВОЕ: находим handler и оборачиваем RoleGuard
		handler, ok := router.Lookup(name)
		if !ok {
			log.Warn("command: not found")
			response.WriteError(w, http.StatusNotFound, response.CodeNotFound, "command not found")
			return
		}
		guarded := RoleGuard(name, handler)

		result, err := guarded(r.Context(), handlerCmd)
		if err != nil {
			log.Warn("command: dispatch failed", "error", err)
			resp := response.FromError(err)
			resp.WriteJSON(w, getStatusCodeForError(resp.Error.Code))
			return
		}

		log.Info("command: executed")
		if result != nil {
			response.WriteSuccess(w, result)
		} else {
			response.WriteSuccess(w, map[string]string{"status": "ok"})
		}
	}
}
