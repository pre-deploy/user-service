package handlers

import (
	"errors"
	"net/http"

	"github.com/pre-deploy/user-service/internal/api"
	"github.com/pre-deploy/user-service/internal/domain"
)

func toErrorResponse(err error) (int, api.ErrorResponse) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInvalidUserName):
		return http.StatusBadRequest, api.ErrorResponse{
			Error:   "BadRequest",
			Message: err.Error(),
		}
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, api.ErrorResponse{
			Error:   "NotFound",
			Message: err.Error(),
		}
	case errors.Is(err, domain.ErrAlreadyExists):
		return http.StatusConflict, api.ErrorResponse{
			Error:   "Conflict",
			Message: err.Error(),
		}
	default:
		// Внутренние детали (например, ошибки SQL) наружу не отдаем
		return http.StatusInternalServerError, api.ErrorResponse{
			Error:   "InternalServerError",
			Message: "Internal server error",
		}
	}
}
