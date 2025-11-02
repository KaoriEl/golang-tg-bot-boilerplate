package strategies

import (
	"context"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/domain"
	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type HandlerStrategy interface {
	CanHandle(ctx context.Context, user *domain.User, update *models.Update) bool
	Handle(ctx context.Context, user *domain.User, update *models.Update) (*tgbot.SendMessageParams, error)
}
