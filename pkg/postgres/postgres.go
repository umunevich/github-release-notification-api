package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMaxPoolSize  = 10
	defaultConnAttempts = 5
	defaultConnTimeout  = 2 * time.Second
)

type Config struct {
	URL          string
	MaxPoolSize  int32
	ConnAttempts int
	ConnTimeout  time.Duration
}

type Postgres struct {
	Pool *pgxpool.Pool
}

func New(ctx context.Context, cfg Config) (*Postgres, error) {
	if cfg.MaxPoolSize == 0 {
		cfg.MaxPoolSize = defaultMaxPoolSize
	}
	if cfg.ConnAttempts == 0 {
		cfg.ConnAttempts = defaultConnAttempts
	}
	if cfg.ConnTimeout == 0 {
		cfg.ConnTimeout = defaultConnTimeout
	}

	poolConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	poolConfig.MaxConns = cfg.MaxPoolSize

	var pool *pgxpool.Pool

	for i := 0; i < cfg.ConnAttempts; i++ {
		pool, err = pgxpool.NewWithConfig(ctx, poolConfig)
		if err == nil {
			pingErr := pool.Ping(ctx)
			if pingErr == nil {
				return &Postgres{Pool: pool}, nil
			}
			err = pingErr
		}

		time.Sleep(cfg.ConnTimeout)
	}

	return nil, fmt.Errorf("cannot connect to postgres after %d attempts: %w",
		cfg.ConnAttempts, err)
}

func (p *Postgres) Close() {
	if p.Pool != nil {
		p.Pool.Close()
	}
}
