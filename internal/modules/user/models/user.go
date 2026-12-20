package models

import (
	"time"

	"github.com/uptrace/bun"
)

type User struct {
	bun.BaseModel    `bun:"table:users,alias:u"`
	ID               int64     `bun:"id,pk,autoincrement"`
	TelegramID       int64     `bun:"telegram_id,unique"`
	ChatID           int64     `bun:"chat_id,unique"`
	TelegramUsername string    `bun:"telegram_username,unique"`
	FirstName        string    `bun:"first_name"`
	SerName          string    `bun:"ser_name"`
	LastName         string    `bun:"last_name"`
	Email            string    `bun:"email,unique"`
	CreatedAt        time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}
