package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/config"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/db"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/logger"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/repository"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/service"
	tgbot "github.com/go-telegram/bot"
	"go.uber.org/fx"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	app := fx.New(
		fx.Provide(
			func() context.Context { return ctx },
			config.MustLoadConfig,
			db.NewBunDB,
			NewHTTPClient,
			logger.NewLogger,
		),
		repository.Module,
		bot.Module,
		service.Module,
		fx.Invoke(run, runMigrations),
	)

	startCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := app.Start(startCtx); err != nil {
		log.Printf("failed to start app: %v", err)

		return
	}

	<-ctx.Done()

	stopCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := app.Stop(stopCtx); err != nil {
		log.Printf("failed to stop app: %v", err)

		return
	}
}

func NewHTTPClient() (*http.Client, time.Duration) {
	timeout := 60 * time.Second
	client := &http.Client{Timeout: timeout}

	return client, timeout
}

func run(lc fx.Lifecycle, b *tgbot.Bot, appCtx context.Context) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go b.Start(appCtx)

			return nil
		},
		OnStop: func(_ context.Context) error {
			go func() {
				_, err := b.Close(appCtx)
				if err != nil {
					log.Printf("failed to stop bot: %v", err)
				}
			}()

			return nil
		},
	})
}

func runMigrations(lc fx.Lifecycle, cfg *config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Println("Running DB migrations...")
			db.Migrate(cfg.DBConnectionString, false)
			log.Println("DB migrations finished")

			return nil
		},
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})
}
