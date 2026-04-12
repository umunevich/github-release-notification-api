package migration

import (
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Config struct {
	Dir string
}

func Run(pool *pgxpool.Pool, cfg Config) error {
	databaseURL, ok := os.LookupEnv("PG_URL")
	if !ok || databaseURL == "" {
		log.Fatal("migrate: PG_URL is not set")
	}

	if !strings.Contains(databaseURL, "sslmode") {
		databaseURL += "?sslmode=disable"
	}

	var (
		m   *migrate.Migrate
		err error
	)

	for attempts := 4; attempts > 0; attempts-- {
		m, err = migrate.New("file:///migrations", databaseURL)
		if err == nil {
			break
		}

		log.Printf("migrate: retrying... attempts left: %d", attempts)
		time.Sleep(time.Second)
	}

	if err != nil {
		log.Fatalf("migrate: connection error: %s", err)
	}

	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("migrate: up error: %s", err)
	}

	log.Println("migrate: success")
	return nil
}
