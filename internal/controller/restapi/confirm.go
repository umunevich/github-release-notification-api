package restapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/umunevich/github-release-notification-api/internal/controller/restapi/response"
)

func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")

	err := h.confirmUC.Execute(r.Context(), token)
	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, response.MessageResponse{
		Message: "Subscription confirmed successfully",
	})
}
