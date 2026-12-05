package handlers

import (
	"context"
	"net/http"

	"github.com/pre-deploy/user-service/internal/api"
	"github.com/pre-deploy/user-service/internal/domain"
)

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

// RegisterRoutes удовлетворяет интерфейсу RouteRegistrar из router.go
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
	createdUser, err := h.service.CreateUser(ctx, request.Body.Name)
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

// ListUsers реализует метод из сгенерированного api.StrictServerInterface
func (h *UserHandler) ListUsers(ctx context.Context, request api.ListUsersRequestObject) (api.ListUsersResponseObject, error) {
	if request.Params.Offset != nil {
		if *request.Params.Offset < 0 {
			// В strict-server можно вернуть типизированный 400 ответ (если описан в OpenAPI)
			return api.ListUsers400Response{}, nil
		}
	}

	// 2. Передаем чистый int64 в сервис (не привязываем сервис к типам пакетa api)
	users, err := h.service.ListUsersByCursor(ctx, *request.Params.Offset)
	if err != nil {
		return nil, err
	}

	// 3. Маппим []domain.User -> []api.User и оборачиваем в ответ strict-server
	apiUsers := toAPIUsers(users)
	return api.ListUsers200JSONResponse(apiUsers), nil
}

func toAPIUsers(users []domain.User) []api.User {
	// Инициализируем с длиной 0, чтобы пустой список сериализовался в [], а не в null
	res := make([]api.User, 0, len(users))

	for _, u := range users {
		apiUser := api.User{
			Id:   u.ID,
			Name: u.Username,
		}

		res = append(res, apiUser)
	}

	return res
}
