package telegrambot

import (
	"context"
	telegrambot "tgbot/internal/modules/telegram_bot"
	"tgbot/internal/modules/user"
	usersvc "tgbot/internal/modules/user/services"
)

type userAdapter struct {
	svc *usersvc.UserService
}

func (a *userAdapter) Register(ctx context.Context, u *telegrambot.RegisterUser) (int64, error) {
	res, err := a.svc.Register(ctx, &usersvc.RegisterInput{
		TelegramID:       u.TelegramID,
		TelegramUsername: u.TelegramUsername,
		FirstName:        u.FirstName,
		SerName:          u.SerName,
		LastName:         u.LastName,
		Email:            u.Email,
	})
	if err != nil {
		return 0, err
	}

	return res.ID, nil
}

type TelegramBotApp struct {
	module *telegrambot.TelegramBotModule
}

func New(token string, userModule *user.UserModule) (*TelegramBotApp, error) {
	m, err := telegrambot.New(token, &userAdapter{svc: userModule.Service})
	if err != nil {
		return nil, err
	}

	return &TelegramBotApp{module: m}, nil
}

func (a *TelegramBotApp) Start(ctx context.Context) {
	a.module.Start(ctx)
}
