package repository

import (
	"context"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/domain"
	"github.com/uptrace/bun"
)

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	FindByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error)
	Update(ctx context.Context, u *domain.User) error
	Delete(ctx context.Context, telegramID int64) error
	Exists(ctx context.Context, telegramID int64) (bool, error)
	EnsureExists(ctx context.Context, u *domain.User) error
}

type userRepository struct {
	db *bun.DB
}

func NewUserRepository(db *bun.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, u *domain.User) error {
	_, err := r.db.NewInsert().Model(u).Exec(ctx)

	return err
}

func (r *userRepository) FindByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error) {
	u := new(domain.User)
	err := r.db.NewSelect().
		Model(u).
		Where("telegram_id = ?", telegramID).
		Scan(ctx)

	return u, err
}

func (r *userRepository) Update(ctx context.Context, u *domain.User) error {
	_, err := r.db.NewUpdate().
		Model(u).
		Where("telegram_id = ?", u.TelegramID).
		Exec(ctx)

	return err
}

func (r *userRepository) Delete(ctx context.Context, telegramID int64) error {
	_, err := r.db.NewDelete().
		Model((*domain.User)(nil)).
		Where("telegram_id = ?", telegramID).
		Exec(ctx)

	return err
}

func (r *userRepository) Exists(ctx context.Context, telegramID int64) (bool, error) {
	var exists bool
	count, err := r.db.NewSelect().
		Model((*domain.User)(nil)).
		Where("telegram_id = ?", telegramID).
		Count(ctx)
	if err != nil {
		return false, err
	}
	exists = count > 0

	return exists, nil
}

func (r *userRepository) EnsureExists(ctx context.Context, u *domain.User) error {
	_, err := r.db.NewInsert().
		Model(u).
		On("CONFLICT (telegram_id) DO UPDATE").
		Set("username = EXCLUDED.username, first_name = EXCLUDED.first_name, last_name = EXCLUDED.last_name").
		Exec(ctx)

	return err
}
