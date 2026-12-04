package handlers

import (
	"context"
	"net/http"

	"github.com/pre-deploy/user-service/internal/domain"
	"github.com/pre-deploy/user-service/internal/generated/api"
)

// UserService описывает интерфейс вашего доменного сервиса из internal/domain/userservice.go
type UserService interface {
	Create(ctx context.Context, name string) (domain.User, error)
	GetByID(ctx context.Context, id int64) (domain.User, error)
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

// RegisterRoutes удовлетворяет интерфейсу RouteRegistrar из вашего router.go
func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	strictHandler := api.NewStrictHandler(h, nil)

	api.HandlerWithOptions(strictHandler, api.StdHTTPServerOptions{
		BaseURL:    "/api/v1",
		BaseRouter: mux,
	})
}

// CreateUser реализует метод из сгенерированного api.StrictServerInterface
func (h *UserHandler) CreateUser(ctx context.Context, request api.CreateUserRequestObject) (api.CreateUserResponseObject, error) {
	// 1. Вызываем бизнес-логику (domain)
	createdUser, err := h.service.Create(ctx, request.Body.Name)
	if err != nil {
		// В strict-server возврат error автоматически отдаст 500 Internal Server Error
		return nil, err
	}

	// 2. Маппим доменную модель в DTO ответа и возвращаем статус 201
	return api.CreateUser201JSONResponse{
		Id:   createdUser.ID,
		Name: createdUser.Username,
	}, nil
}

// GetUser реализует метод из сгенерированного api.StrictServerInterface
func (h *UserHandler) GetUser(ctx context.Context, request api.GetUserRequestObject) (api.GetUserResponseObject, error) {
	userByID, err := h.service.GetByID(ctx, request.UserId)
	if err != nil {
		// В strict-server возврат error автоматически отдаст 500 Internal Server Error
		return nil, err
	}
	return api.GetUser200JSONResponse{
		Id:   userByID.ID,
		Name: userByID.Username,
	}, nil
}
