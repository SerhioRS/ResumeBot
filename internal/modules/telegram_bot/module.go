package telegrambot

import (
	"context"
	"fmt"
	"tgbot/internal/modules/telegram_bot/handlers"
	"tgbot/internal/modules/telegram_bot/services"

	"github.com/go-telegram/bot"
)

type (
	UserRegister = services.UserRegister
	RegisterUser = services.RegisterUser
)

type TelegramBotModule struct {
	bot *bot.Bot
}

func New(token string, users UserRegister) (*TelegramBotModule, error) {
	svc := services.New(users)
	h := handlers.New(svc)

	b, err := bot.New(token)
	if err != nil {
		return nil, fmt.Errorf("create bot is failed: %w", err)
	}

	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, h.Start)

	return &TelegramBotModule{
		bot: b,
	}, nil
}

func (m *TelegramBotModule) Start(ctx context.Context) {
	m.bot.Start(ctx)
}
