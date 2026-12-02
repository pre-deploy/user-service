package httptransport

import (
	"log/slog"
	"net/http"
	"time"
)

// RouteRegistrar описывает любой хендлер, умеющий регистрировать свои маршруты.
// Позволяет добавлять новые группы ручек, не раздувая конструктор роутера.
type RouteRegistrar interface {
	RegisterRoutes(mux *http.ServeMux)
}

func NewRouter(log *slog.Logger, handlers ...RouteRegistrar) http.Handler {
	mux := http.NewServeMux()

	// Системный эндпоинт для проверки здоровья сервиса (healthcheck)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	// Регистрация бизнес-хендлеров (например, OrderHandler, UserHandler)
	for _, h := range handlers {
		h.RegisterRoutes(mux)
	}

	// Оборачиваем роутер в цепочку middleware (выполняются снаружи внутрь)
	var handler http.Handler = mux
	handler = loggingMiddleware(log, handler)
	handler = recoveryMiddleware(log, handler)

	return handler
}

func recoveryMiddleware(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Error("panic recovered", slog.Any("error", err), slog.String("path", r.URL.Path))
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Info("http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Duration("duration", time.Since(start)),
		)
	})
}
