package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/drobyshevv/sso/internal/config"
	_ "github.com/lib/pq"
)

type Storage struct {
	db *sql.DB
}

func NewStorage(cfg config.DBConfig) (*Storage, error) {
	const op = "storage.postgres.NewStorage"
	dsn := fmt.Sprintf("host=%s dbname=%s user=%s password=%s sslmode=%s",
		cfg.Host, cfg.Name, cfg.User, cfg.Secret, cfg.SslMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cansel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cansel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("%s: ping failed: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}
