package services

import "context"

type RegisterUser struct {
	TelegramID       int64
	TelegramUsername string
	FirstName        string
	SerName          string
	LastName         string
	Email            string
}

type UserRegister interface {
	Register(ctx context.Context, input *RegisterUser) (userID int64, err error)
}

type TelegramBotService struct {
	users UserRegister
}

func New(users UserRegister) *TelegramBotService {
	return &TelegramBotService{users: users}
}

func (s *TelegramBotService) Start(ctx context.Context, u *RegisterUser) (string, error) {
	if _, err := s.users.Register(ctx, u); err != nil {
		return "", err
	}

	// ToDo replace magic string with a proper message or template
	return "Welcome to the bot, " + u.TelegramUsername + "! You have been successfully registered.", nil
}
