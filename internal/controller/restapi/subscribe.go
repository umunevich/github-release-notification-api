package restapi

import (
	"encoding/json"
	"net/http"

	"github.com/umunevich/github-release-notification-api/internal/controller/restapi/response"
	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
	usecase "github.com/umunevich/github-release-notification-api/internal/usecase/subscribe"
)

type SubscribeRequest struct {
	Email      string `json:"email"`
	Repository string `json:"repo"`
}

func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	w.Header().Set("Content-Type", "application/json")

	var req SubscribeRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		response.WriteError(w, apperror.BadRequest("Invalid request body"))
		return
	}

	if req.Email == "" || req.Repository == "" {
		response.WriteError(w, apperror.BadRequest("Email and repository are required"))
		return
	}

	err := h.subscribeUC.Execute(r.Context(), usecase.Command{
		Email: req.Email,
		Repo:  req.Repository,
	})

	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, response.MessageResponse{
		Message: "Subscription successful. Confirmation email sent.",
	})
}
