package bot

import (
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/handlers"
	"go.uber.org/fx"
)

var Module = fx.Options(
	handlers.Module,
	fx.Provide(NewBot),
)
