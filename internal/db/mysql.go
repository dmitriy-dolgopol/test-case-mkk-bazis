// Package db отвечает за подключение к MySQL и Redis, а также за применение миграций.
package db

import (
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"taskmanager/internal/config"
)

// NewMySQL открывает пул соединений с MySQL согласно конфигурации connection pooling.
func NewMySQL(cfg config.DatabaseConfig) (*sqlx.DB, error) {
	dbx, err := sqlx.Connect("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("connect mysql: %w", err)
	}

	dbx.SetMaxOpenConns(cfg.MaxOpenConns)
	dbx.SetMaxIdleConns(cfg.MaxIdleConns)
	dbx.SetConnMaxLifetime(cfg.ConnMaxLifetime())

	if err := dbx.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return dbx, nil
}
