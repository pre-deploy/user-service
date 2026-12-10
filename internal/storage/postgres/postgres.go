//go:build !goverter

package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pre-deploy/user-service/internal/domain"
	"github.com/pre-deploy/user-service/internal/storage/postgres/db"
)

type Config struct {
	URL          string `env:"URL"`
	MaxOpenConns int32  `env:"MAX_OPEN_CONNS" envDefault:"10"`
}

type PostgresStorage struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

var _ domain.Storage = (*PostgresStorage)(nil) // Check compliance

func New(ctx context.Context, cfg Config) (*PostgresStorage, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, err
	}
	poolCfg.MaxConns = cfg.MaxOpenConns

	// Подключаемся через pgxpool
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, err
	}

	return &PostgresStorage{
		pool: pool,
		q:    db.New(pool),
	}, pool.Ping(ctx)
}

func (s *PostgresStorage) ExecTx(ctx context.Context, fn func(domain.Storage) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	txStorage := &PostgresStorage{
		pool: s.pool,
		q:    s.q.WithTx(tx),
	}

	if err := fn(txStorage); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx err: %v, rollback err: %v", err, rbErr)
		}
		return err
	}

	return tx.Commit(ctx)
}

func (s *PostgresStorage) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}
