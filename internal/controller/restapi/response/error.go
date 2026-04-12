package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
)

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func WriteError(w http.ResponseWriter, err error) {
	var appErr *apperror.AppError

	w.Header().Set("Content-Type", "application/json")

	if errors.As(err, &appErr) {
		w.WriteHeader(mapCode(appErr.Code))

		_ = json.NewEncoder(w).Encode(errorResponse{
			Error: appErr.Message,
			Code:  appErr.Code,
		})
		return
	}

	w.WriteHeader(http.StatusInternalServerError)

	_ = json.NewEncoder(w).Encode(errorResponse{
		Error: "internal server error",
		Code:  apperror.CodeInternal,
	})
}

func mapCode(code string) int {
	switch code {
	case apperror.CodeBadRequest:
		return http.StatusBadRequest
	case apperror.CodeNotFound:
		return http.StatusNotFound
	case apperror.CodeConflict:
		return http.StatusConflict
	case apperror.CodeUnauthorized:
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}
