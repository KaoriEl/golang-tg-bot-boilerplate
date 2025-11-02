package service

import (
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/service/default_service"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/service/user_service"
	"go.uber.org/fx"
)

var Module = fx.Options(
	user_service.Module,
	default_service.Module,
)
