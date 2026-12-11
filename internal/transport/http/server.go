package httptransport

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Config struct {
	IPaddr string `env:"IPADDR" envDefault:"0.0.0.0"`
	Port   string `env:"PORT" envDefault:"8880"`
}

type Server struct {
	server *http.Server
	log    *slog.Logger
}

func NewServer(cfg Config, handler http.Handler, log *slog.Logger) *Server {
	log.Debug("http server configured", slog.String("addr", cfg.IPaddr))
	log.Debug("http server configured", slog.String("port", cfg.Port))

	return &Server{
		server: &http.Server{
			Addr:              cfg.IPaddr + ":" + cfg.Port,
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      15 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		log: log,
	}
}

// Run запускает HTTP-сервер и блокируется до ошибки или отмены контекста.
// Реализует интерфейс Runner для совместного запуска с воркерами/брокерами.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		s.log.Info("starting HTTP server", slog.String("addr", s.server.Addr))
		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http listen and serve: %w", err)
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		s.log.Info("shutting down HTTP server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := s.server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("http server shutdown: %w", err)
		}
		s.log.Info("HTTP server stopped gracefully")
		return nil
	}
}
