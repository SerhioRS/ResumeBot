package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"tgbot/internal/database"
	"tgbot/internal/database/migrations"

	"github.com/joho/godotenv"
	"github.com/uptrace/bun/migrate"
)

func main() {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		log.Fatal("usage: migrate [init|up|down|status|create <name>]")
	}

	db, err := database.New(database.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Database: os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	m := migrate.NewMigrator(db, migrations.Migrations)

	switch os.Args[1] {
	case "init":
		err = m.Init(ctx)
	case "up":
		if err = m.Lock(ctx); err != nil {
			break
		}
		var group *migrate.MigrationGroup
		group, err = m.Migrate(ctx)
		_ = m.Unlock(ctx) // снимаем сразу, до возможного log.Fatal
		if err == nil {
			fmt.Printf("migrated to %s\n", group)
		}
	case "down":
		if err = m.Lock(ctx); err != nil {
			break
		}
		defer m.Unlock(ctx)
		var group *migrate.MigrationGroup
		group, err = m.Rollback(ctx)
		if err == nil {
			fmt.Printf("rolled back %s\n", group)
		}
	case "status":
		var ms migrate.MigrationSlice
		ms, err = m.MigrationsWithStatus(ctx)
		if err == nil {
			fmt.Printf("migrations: %s\n", ms)
			fmt.Printf("unapplied: %s\n", ms.Unapplied())
		}
	case "create":
		if len(os.Args) < 3 {
			log.Fatal("usage: migrate create <name>")
		}
		var files []*migrate.MigrationFile
		files, err = m.CreateSQLMigrations(ctx, os.Args[2])
		if err == nil {
			for _, f := range files {
				fmt.Printf("created %s\n", f.Path)
			}
		}
	default:
		log.Fatalf("unknown command %q", os.Args[1])
	}

	if err != nil {
		log.Fatal(err)
	}
}
