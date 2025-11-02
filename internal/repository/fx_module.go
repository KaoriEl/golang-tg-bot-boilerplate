package repository

import (
	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/db"
	"go.uber.org/fx"
)

var Module = fx.Provide(
	func(database *db.Database) UserRepository {
		return NewUserRepository(database.DB)
	},
)
