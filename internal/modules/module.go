package modules

import (
	"tgbot/internal/modules/user"

	"github.com/uptrace/bun"
)

type Container struct {
	UserModule user.UserModule
}
type Module struct {
	Db        *bun.DB
	Container Container
}

func New(db *bun.DB) *Module {
	user.New(db)

	container := &Container{
		UserModule: *user.New(db),
	}

	return &Module{Db: db, Container: *container}
}
