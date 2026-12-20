package database

import (
	"tgbot/internal/database"

	"github.com/uptrace/bun"
)

type Database struct {
	cfg database.Config
	Db  *bun.DB
}

func New(cfg database.Config) (*Database, error) {
	db, err := database.New(cfg)
	if err != nil {
		return nil, err
	}

	return &Database{cfg: cfg, Db: db}, nil
}

func (d *Database) Close() error {
	return d.Db.Close()
}
