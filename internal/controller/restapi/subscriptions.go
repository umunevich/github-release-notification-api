package restapi

import (
	"net/http"

	"github.com/umunevich/github-release-notification-api/internal/controller/restapi/response"
	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
)

func (h *Handler) GetSubscriptions(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")

	if email == "" {
		response.WriteError(w, apperror.BadRequest("email is required"))
		return
	}

	subs, err := h.getSubsUC.Execute(r.Context(), email)
	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, subs)
}
