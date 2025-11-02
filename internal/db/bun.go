package db

import (
	"context"
	"database/sql"
	"log"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/config"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"go.uber.org/fx"
)

type Database struct {
	*bun.DB
}

func NewBunDB(cfg *config.Config, lc fx.Lifecycle) *Database {
	dsn := cfg.DBConnectionString

	sqldb := sql.OpenDB(pgdriver.NewConnector(
		pgdriver.WithDSN(dsn + "?sslmode=disable"),
	))
	db := bun.NewDB(sqldb, pgdialect.New())

	// lifecycle hooks
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := db.PingContext(ctx); err != nil {
				log.Fatalf("failed to connect to database: %v", err)
			}
			log.Println("✅ connected to PostgreSQL via Bun")

			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Println("🔌 closing database connection")

			return db.Close()
		},
	})

	return &Database{db}
}
