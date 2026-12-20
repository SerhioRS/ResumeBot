package backend

import (
	"context"
	telegrambot "tgbot/internal/app/telegram_bot"
	"tgbot/internal/modules/user"

	"github.com/uptrace/bun"
)

type AppBackend struct {
	Db  *bun.DB
	bot *telegrambot.TelegramBotApp
}

func New(db *bun.DB, tgToken string) (*AppBackend, error) {
	userModule := user.New(db)

	bot, err := telegrambot.New(tgToken, userModule)
	if err != nil {
		return nil, err
	}
	return &AppBackend{Db: db, bot: bot}, nil
}

func (a *AppBackend) Start(ctx context.Context) {
	a.bot.Start(ctx)
}
