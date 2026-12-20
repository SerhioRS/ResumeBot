package services

import (
	"context"
	"tgbot/internal/modules/user/models"
	"tgbot/internal/modules/user/repository"
)

type UserService struct {
	userRepository *repository.UserRepository
}

type RegisterInput struct {
	TelegramID       int64
	TelegramUsername string
	FirstName        string
	SerName          string
	LastName         string
	Email            string
}

type User struct {
	ID               int64
	TelegramID       int64
	TelegramUsername string
	FirstName        string
	SerName          string
	LastName         string
	Email            string
}

func New(userRepository *repository.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (s *UserService) Register(ctx context.Context, input *RegisterInput) (*User, error) {
	row := &models.User{
		TelegramID:       input.TelegramID,
		TelegramUsername: input.TelegramUsername,
		FirstName:        input.FirstName,
		SerName:          input.SerName,
		LastName:         input.LastName,
		Email:            input.Email,
	}

	if err := s.userRepository.Upsert(ctx, row); err != nil {
		return nil, err
	}

	return &User{
		ID:               row.ID,
		TelegramID:       row.TelegramID,
		TelegramUsername: row.TelegramUsername,
		FirstName:        row.FirstName,
		SerName:          row.SerName,
		LastName:         row.LastName,
		Email:            row.Email,
	}, nil
}
