// Package integration содержит интеграционные тесты репозиториев, поднимающие
// реальный MySQL через testcontainers-go.
package integration

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"

	"taskmanager/internal/db"
)

var testDB *sqlx.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, err := tcmysql.Run(ctx,
		"mysql:8.0.36",
		tcmysql.WithDatabase("taskmanager_test"),
		tcmysql.WithUsername("taskuser"),
		tcmysql.WithPassword("taskpass"),
	)
	if err != nil {
		log.Fatalf("не удалось запустить контейнер MySQL: %v", err)
	}
	defer func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			log.Printf("не удалось остановить контейнер MySQL: %v", err)
		}
	}()

	dsn, err := container.ConnectionString(ctx, "parseTime=true", "charset=utf8mb4", "loc=UTC", "multiStatements=true", "clientFoundRows=true")
	if err != nil {
		log.Fatalf("не удалось получить строку подключения: %v", err)
	}

	sqlxDB, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		log.Fatalf("не удалось подключиться к тестовой MySQL: %v", err)
	}
	testDB = sqlxDB

	if err := db.RunMigrations(testDB); err != nil {
		log.Fatalf("не удалось применить миграции: %v", err)
	}

	code := m.Run()

	_ = testDB.Close()
	os.Exit(code)
}

// truncateAll очищает все таблицы между тестами, сохраняя схему.
func truncateAll(t *testing.T) {
	t.Helper()

	tables := []string{"task_comments", "task_history", "tasks", "team_members", "teams", "users"}

	if _, err := testDB.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk checks: %v", err)
	}
	defer func() {
		if _, err := testDB.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
			t.Fatalf("enable fk checks: %v", err)
		}
	}()

	for _, table := range tables {
		if _, err := testDB.Exec(fmt.Sprintf("TRUNCATE TABLE %s", table)); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
}
