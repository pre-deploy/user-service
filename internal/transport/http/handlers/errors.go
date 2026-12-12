package handlers

import (
	"errors"
	"net/http"

	restapi "github.com/pre-deploy/sync-service/internal/api/rest"
	"github.com/pre-deploy/sync-service/internal/domain"
)

func toErrorResponse(err error) (int, restapi.ErrorResponse) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInvalidUserName):
		return http.StatusBadRequest, restapi.ErrorResponse{
			Error:   "BadRequest",
			Message: err.Error(),
		}
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, restapi.ErrorResponse{
			Error:   "NotFound",
			Message: err.Error(),
		}
	case errors.Is(err, domain.ErrAlreadyExists):
		return http.StatusConflict, restapi.ErrorResponse{
			Error:   "Conflict",
			Message: err.Error(),
		}
	default:
		// Внутренние детали (например, ошибки SQL) наружу не отдаем
		return http.StatusInternalServerError, restapi.ErrorResponse{
			Error:   "InternalServerError",
			Message: "Internal server error",
		}
	}
}
