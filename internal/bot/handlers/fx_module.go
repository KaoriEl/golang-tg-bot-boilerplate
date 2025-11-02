package handlers

import (
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/handlers/bot_router"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/handlers/strategies"
	"go.uber.org/fx"
)

var Module = fx.Options(
	strategies.Module,
	fx.Provide(bot_router.NewRouter),
)
