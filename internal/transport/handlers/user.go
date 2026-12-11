//go:build !goverter

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/pre-deploy/user-service/internal/api"
	"github.com/pre-deploy/user-service/internal/domain"
)

var conv = &ConverterImpl{}

// UserService описывает интерфейс вашего доменного сервиса из internal/domain/userservice.go
// Передаем интерфейс, чтобы отвязаться от конкретного доменного сервиса для моков и тестирования
type UserService interface {
	CreateUser(ctx context.Context, name string) (domain.User, error)
	GetByID(ctx context.Context, id int64) (domain.User, error)
	ListUsersByCursor(ctx context.Context, id int64) ([]domain.User, error)
}

// Поля UserHandler должны соответствовать полям из api.StrictServerInterface
type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	// Единая функция для форматирования JSON-ошибок
	writeJSONError := func(w http.ResponseWriter, statusCode int, msg string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(api.ErrorResponse{
			Error:   "Error",
			Message: msg,
		})
	}

	// 1. Обработка ошибок внутри хендлеров (например, return nil, err -> 500)
	strictHandler := api.NewStrictHandlerWithOptions(h, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeJSONError(w, http.StatusBadRequest, err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			// Сюда попадает err, когда вы делаете return nil, err в методе хендлера
			// Здесь можно также маппить доменные ошибки (например, ErrNotFound -> 404)
			writeJSONError(w, http.StatusInternalServerError, "internal server error")
		},
	})

	// 2. Обработка ошибок парсинга параметров на уровне роутера
	api.HandlerWithOptions(strictHandler, api.StdHTTPServerOptions{
		BaseURL:    "/api/v1",
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeJSONError(w, http.StatusBadRequest, err.Error())
		},
	})
}

// CreateUser реализует метод из сгенерированного api.StrictServerInterface
func (h *UserHandler) CreateUser(ctx context.Context, request api.CreateUserRequestObject) (api.CreateUserResponseObject, error) {
	if request.Body == nil {
		code, body := toErrorResponse(domain.ErrInvalidInput)
		return api.CreateUserdefaultJSONResponse{
			StatusCode: code,
			Body:       body,
		}, nil
	}
	createdUser, err := h.service.CreateUser(ctx, request.Body.Name)
	if err != nil {
		code, body := toErrorResponse(domain.ErrInvalidInput)
		return api.CreateUserdefaultJSONResponse{
			StatusCode: code,
			Body:       body,
		}, nil
	}

	return api.CreateUser201JSONResponse(conv.ToAPIUser(createdUser)), nil
}

// GetUser реализует метод из сгенерированного api.StrictServerInterface
func (h *UserHandler) GetUser(ctx context.Context, request api.GetUserRequestObject) (api.GetUserResponseObject, error) {
	userByID, err := h.service.GetByID(ctx, request.UserId)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			code, body := toErrorResponse(err)
			return api.GetUserdefaultJSONResponse{
				StatusCode: code,
				Body:       body}, nil
		}
		// Любая другая непредвиденная ошибка (например, отвал БД) уйдёт в 500
		return nil, err
	}

	return api.GetUser200JSONResponse(conv.ToAPIUser(userByID)), nil
}

// ListUsers реализует метод из сгенерированного api.StrictServerInterface
func (h *UserHandler) ListUsers(ctx context.Context, request api.ListUsersRequestObject) (api.ListUsersResponseObject, error) {
	var offset int64 = 0
	if request.Params.Offset != nil {
		offset = *request.Params.Offset
		if offset < 0 {
			code, body := toErrorResponse(domain.ErrInvalidInput)
			return api.ListUsersdefaultJSONResponse{
				StatusCode: code,
				Body:       body,
			}, nil
		}
	}

	// 2. Передаем чистый int64 в сервис (не привязываем сервис к типам пакетa api)
	users, err := h.service.ListUsersByCursor(ctx, offset)
	if err != nil {
		code, body := toErrorResponse(domain.ErrInvalidInput)
		return api.ListUsersdefaultJSONResponse{
			StatusCode: code,
			Body:       body,
		}, nil
	}

	// 3. Маппим []domain.User -> []api.User и оборачиваем в ответ strict-server
	return api.ListUsers200JSONResponse(conv.ToAPIUserList(users)), nil
}
