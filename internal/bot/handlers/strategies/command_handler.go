package strategies

import (
	"context"
	"strings"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/domain"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/service/default_service"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/service/user_service"
	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type CommandHandler struct {
	userSvc    *user_service.UserService
	defaultSvc *default_service.DefaultService
}

func NewCommandHandler(userSvc *user_service.UserService, defaultSvc *default_service.DefaultService) *CommandHandler {
	return &CommandHandler{
		userSvc:    userSvc,
		defaultSvc: defaultSvc,
	}
}

func (h *CommandHandler) CanHandle(ctx context.Context, user *domain.User, update *models.Update) bool {
	return strings.HasPrefix(update.Message.Text, "/")
}

func (h *CommandHandler) Handle(
	ctx context.Context,
	user *domain.User,
	update *models.Update,
) (*tgbot.SendMessageParams, error) {
	switch update.Message.Text {
	case "/start":
		return h.userSvc.OnUserStart(ctx, user)
	default:
		return h.defaultSvc.OnUnknownCommand(user)
	}
}
