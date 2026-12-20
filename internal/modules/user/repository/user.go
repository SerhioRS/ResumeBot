package repository

import (
	"context"
	"tgbot/internal/modules/user/models"

	"github.com/uptrace/bun"
)

type UserRepository struct {
	Db *bun.DB
}

func New(db *bun.DB) *UserRepository {
	return &UserRepository{
		Db: db,
	}
}

func (r *UserRepository) Upsert(ctx context.Context, user *models.User) error {
	_, err := r.Db.NewInsert().
		Model(user).
		On("CONFLICT (telegram_id) DO UPDATE").
		Set("telegram_username = EXCLUDED.telegram_username").
		Set("first_name = EXCLUDED.first_name").
		Set("ser_name = EXCLUDED.ser_name").
		Set("last_name = EXCLUDED.last_name").
		Set("email = EXCLUDED.email").
		Returning("id").
		Exec(ctx)

	return err
}
