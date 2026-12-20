package user

import (
	"tgbot/internal/modules/user/repository"
	"tgbot/internal/modules/user/services"

	"github.com/uptrace/bun"
)

type UserModule struct {
	Service *services.UserService
}

func New(db *bun.DB) *UserModule {
	repository := repository.New(db)
	service := services.New(repository)
	return &UserModule{
		Service: service,
	}
}
