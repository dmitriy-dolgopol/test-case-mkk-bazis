package db

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jmoiron/sqlx"

	appmigrations "taskmanager/migrations"
)

// RunMigrations применяет все встроенные (embed) миграции к базе данных.
func RunMigrations(dbx *sqlx.DB) error {
	driver, err := mysql.WithInstance(dbx.DB, &mysql.Config{})
	if err != nil {
		return fmt.Errorf("mysql migrate driver: %w", err)
	}

	sourceDriver, err := iofs.New(appmigrations.FS, ".")
	if err != nil {
		return fmt.Errorf("migrate source: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", sourceDriver, "mysql", driver)
	if err != nil {
		return fmt.Errorf("migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}

	return nil
}
