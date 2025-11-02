package domain

import "time"

type User struct {
	UUID       string    `bun:"uuid,pk,nullzero"`
	TelegramID int64     `bun:",unique,notnull"`
	Username   string    `bun:",nullzero"`
	FirstName  string    `bun:",nullzero"`
	LastName   string    `bun:",nullzero"`
	CreatedAt  time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}
