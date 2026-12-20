package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"tgbot/internal/app/backend"
	"tgbot/internal/app/database"
	database2 "tgbot/internal/database"

	"github.com/joho/godotenv"
)

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbCfg := database2.Config{
		Host:     os.Getenv("DB_HOST"),
		User:     os.Getenv("DB_USER"),
		Port:     os.Getenv("DB_PORT"),
		Password: os.Getenv("DB_PASSWORD"),
		Database: os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
		Debug:    os.Getenv("DB_DEBUG") == "true",
	}

	databaseApp, err := database.New(dbCfg)
	if err != nil {
		return err
	}
	defer databaseApp.Close()

	backendApp, err := backend.New(databaseApp.Db, os.Getenv("TELEGRAM_BOT_TOKEN"))
	if err != nil {
		return err
	}

	backendApp.Start(ctx)
	return nil
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env ")
	}

	if err := run(); err != nil {
		log.Fatal(err)
	}
}
