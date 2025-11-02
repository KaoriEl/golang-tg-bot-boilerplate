package handlers

import (
	"context"
	"log/slog"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/handlers/bot_router"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/domain"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/service/user_service"
	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func BaseHandler(
	userSvc *user_service.UserService,
	router *bot_router.Router,
	log *slog.Logger,
) func(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	return func(ctx context.Context, b *tgbot.Bot, update *models.Update) {
		if update == nil || update.Message == nil || update.Message.From == nil {
			return
		}

		from := update.Message.From
		tgUser := &domain.User{
			TelegramID: from.ID,
			Username:   from.Username,
			FirstName:  from.FirstName,
			LastName:   from.LastName,
		}

		if err := userSvc.RegisterTelegramUser(ctx, tgUser); err != nil {
			log.Error("failed to register user",
				"user_id", from.ID,
				"error", err,
			)

			return
		}

		sender := &botSenderAdapter{b: b, log: log}

		router.Dispatch(ctx, tgUser, sender, update)
	}
}

type botSenderAdapter struct {
	b   *tgbot.Bot
	log *slog.Logger
}

func (a *botSenderAdapter) SendMessage(ctx context.Context, params *tgbot.SendMessageParams) (*models.Message, error) {
	msg, err := a.b.SendMessage(ctx, params)
	if err != nil {
		a.log.Error("failed to send Telegram message",
			"chat_id", params.ChatID,
			"text", params.Text,
			"error", err,
		)
	}

	return msg, err
}
