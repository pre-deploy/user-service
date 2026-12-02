package httphandlers

import (
	"context"
	"net/http"

	"github.com/pre-deploy/user-service/internal/domain"
)

// UserHandler отвечает за HTTP-ручки пользователей.
type UserHandler struct {
	service domain.UserService // сюда передаются бизнес-логика или зависимости
}

func NewUserHandler(ctx context.Context, service domain.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

// RegisterRoutes реализует интерфейс RouteRegistrar.
func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	// В Go 1.22+ можно указывать HTTP-метод и параметры прямо в шаблоне:
	mux.HandleFunc("POST /create", h.CreateUser)
	mux.HandleFunc("POST /message", h.SendMessage)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// логика создания пользователя
	ctx := r.Context()

	// Передаем его в доменный сервис
	err := h.service.CreateUser(ctx, "username")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *UserHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	// логика создания пользователя
	//ctx := r.Context()

	// Передаем его в доменный сервис
	//err := h.service.SendMessage(ctx, 1, "OK")
	//if err != nil {
	//http.Error(w, err.Error(), http.StatusInternalServerError)
	//return
	//}

	//w.WriteHeader(http.StatusCreated)
}
