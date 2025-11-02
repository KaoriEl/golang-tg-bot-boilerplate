package default_service

import (
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/domain"
	tgbot "github.com/go-telegram/bot"
)

type DefaultService struct{}

func NewDefaultService() *DefaultService {
	return &DefaultService{}
}

func (s *DefaultService) OnUnknownCommand(tgUser *domain.User) (*tgbot.SendMessageParams, error) {
	params := &tgbot.SendMessageParams{
		ChatID: tgUser.TelegramID,
		Text:   "⚠️ Неизвестная команда. Попробуйте другую.",
	}

	return params, nil
}

func (s *DefaultService) OnUnknownText(tgUser *domain.User) (*tgbot.SendMessageParams, error) {
	params := &tgbot.SendMessageParams{
		ChatID: tgUser.TelegramID,
		Text:   "⚠️ Я не понимаю это сообщение.",
	}

	return params, nil
}
