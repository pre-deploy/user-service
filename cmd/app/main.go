//go:build !goverter

package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/pre-deploy/user-service/internal/config"
	"github.com/pre-deploy/user-service/internal/domain"
	"github.com/pre-deploy/user-service/internal/storage/postgres"

	httptransport "github.com/pre-deploy/user-service/internal/transport/http"
	httphandlers "github.com/pre-deploy/user-service/internal/transport/http/handlers"
)

type Runner interface {
	Run(ctx context.Context) error
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	dbctx, dbcancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer dbcancel()

	var cfg, err = config.MustLoad()
	if err != nil {
		log.Fatalf("failed to parse config: %v", err)
		os.Exit(1)
	}

	// Инициализируем хранилище (работаем только с интерфейсом domain.Storage)
	var pgStore domain.Storage
	pgStore, err = postgres.New(dbctx, cfg.DB)
	if err != nil {
		log.Fatalf("Unable to connect DB: %v", err)
		os.Exit(1)
	}
	defer pgStore.Close()

	httpctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	userService := domain.NewUserService(pgStore)
	userHandler := httphandlers.NewUserHandler(userService)
	router := httptransport.NewRouter(logger, userHandler)
	httpServer := httptransport.NewServer(cfg.HTTP, router, logger)

	// Сюда же можно добавить консьюмер Kafka/RabbitMQ, если он реализует Run(ctx)
	runners := []Runner{
		httpServer,
		// kafkaConsumer,
	}

	// 4. Параллельный запуск всех компонентов микросервиса
	g, gCtx := errgroup.WithContext(httpctx)
	for _, r := range runners {
		runner := r // фиксация переменной цикла (для версий Go < 1.22)
		g.Go(func() error {
			return runner.Run(gCtx)
		})
	}

	// 5. Ожидание завершения всех компонентов или критической ошибки
	if err := g.Wait(); err != nil {
		log.Println("application stopped with error", slog.Any("error", err))
		os.Exit(1)
	}

	log.Println("application exited cleanly")
}
