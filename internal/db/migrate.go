package db

import (
	"database/sql"
	"errors"
	"log"

	"github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

func Migrate(dsn string, retryWithoutSSL bool) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to open connection to database: %v", err)
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			log.Fatalf("Failed to close connection to database: %v", err)
		}
	}(db)

	if err := goose.SetDialect("postgres"); err != nil {
		log.Printf("goose: failed to set dialect: %v", err)

		return
	}

	if err := goose.Up(db, "internal/db/migrations"); err != nil {
		if errors.Is(err, pq.ErrSSLNotSupported) && !retryWithoutSSL {
			Migrate(dsn+"?sslmode=disable", true)
		} else {
			log.Printf("goose up error: %v", err)

			return
		}
	}
}
