package bot_router

import (
	"context"
	"log/slog"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/handlers/strategies"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/bot/types"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/domain"
	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type Router struct {
	strategies []strategies.HandlerStrategy
	log        *slog.Logger
}

func NewRouter(log *slog.Logger, strategies ...strategies.HandlerStrategy) *Router {
	return &Router{
		strategies: strategies,
		log:        log,
	}
}

func (r *Router) Dispatch(ctx context.Context, user *domain.User, sender types.TelegramSender, update *models.Update) {
	if r == nil {
		if _, err := sender.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "⚠️ Ошибка: Router не инициализирован.",
		}); err != nil {
			slog.Error("failed to send router nil message", slog.Any("error", err))
		}

		return
	}

	for _, s := range r.strategies {
		if s.CanHandle(ctx, user, update) {
			message, err := s.Handle(ctx, user, update)
			if err != nil {
				if _, sendErr := sender.SendMessage(ctx, &tgbot.SendMessageParams{
					ChatID: update.Message.Chat.ID,
					Text:   "⚠️ Ошибка при обработке команды.",
				}); sendErr != nil {
					r.log.Error("failed to send error message", "error", sendErr)
				}

				return
			}

			if _, sendErr := sender.SendMessage(ctx, message); sendErr != nil {
				r.log.Error("failed to send message", "chat_id", update.Message.Chat.ID, "error", sendErr)
			}

			return
		}
	}

	if _, err := sender.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Неизвестное действие.",
	}); err != nil {
		r.log.Error("failed to send unknown action message", "chat_id", update.Message.Chat.ID, "error", err)
	}
}
