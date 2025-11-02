package bot

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/handlers"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/handlers/bot_router"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/handlers/strategies"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/config"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/service/default_service"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/service/user_service"
	tgbot "github.com/go-telegram/bot"
)

func NewBot(
	cfg *config.Config,
	log *slog.Logger,
	userSvc *user_service.UserService,
	defaultSvc *default_service.DefaultService,
	httpClient *http.Client,
	timeout time.Duration,
) (*tgbot.Bot, error) {
	if cfg.BotToken == "" {
		log.Warn("TELEGRAM_BOT_TOKEN is empty; bot will likely fail to init")
	}

	router := bot_router.NewRouter(
		log,
		strategies.NewCommandHandler(userSvc, defaultSvc),
		// strategies.NewBattleHandler(...),
		// strategies.NewDialogHandler(...),
	)

	// Опции бота
	opts := []tgbot.Option{
		tgbot.WithHTTPClient(timeout, httpClient),
		tgbot.WithCheckInitTimeout(timeout),
		tgbot.WithDefaultHandler(
			handlers.BaseHandler(userSvc, router, log),
		),
		tgbot.WithWorkers(cfg.Workers),
	}

	b, err := tgbot.New(cfg.BotToken, opts...)
	if err != nil {
		return nil, err
	}

	return b, nil
}
