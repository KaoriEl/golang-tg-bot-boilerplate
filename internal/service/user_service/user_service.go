package user_service

import (
	"context"
	"fmt"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/domain"
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/repository"
	tgbot "github.com/go-telegram/bot"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) RegisterTelegramUser(ctx context.Context, tgUser *domain.User) error {
	if err := s.repo.EnsureExists(ctx, tgUser); err != nil {
		return err
	}

	return nil
}

func (s *UserService) OnUserStart(ctx context.Context, tgUser *domain.User) (*tgbot.SendMessageParams, error) {
	if err := s.repo.EnsureExists(ctx, tgUser); err != nil {
		return nil, err
	}

	params := &tgbot.SendMessageParams{
		ChatID: tgUser.TelegramID,
		Text:   fmt.Sprintf("Добро пожаловать, %s!", tgUser.FirstName),
	}

	return params, nil
}
