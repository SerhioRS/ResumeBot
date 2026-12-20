package handlers

import (
	"context"
	"log"
	"tgbot/internal/modules/telegram_bot/services"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type StartService interface {
	Start(ctx context.Context, u *services.RegisterUser) (string, error)
}

type Handlers struct {
	svc StartService
}

func New(svc StartService) *Handlers {
	return &Handlers{svc: svc}
}

func (h *Handlers) Start(ctx context.Context, b *bot.Bot, upd *models.Update) {
	if upd.Message == nil || upd.Message.From == nil {
		return
	}

	from := upd.Message.From

	text, err := h.svc.Start(ctx, &services.RegisterUser{
		TelegramID:       from.ID,
		TelegramUsername: from.Username,
		FirstName:        from.FirstName,
		SerName:          from.LastName,
		LastName:         from.LastName,
	})

	if err != nil {
		log.Printf("start: %v", err)
		text = "Что-то пошло не так. Попробуйте позже."
	}

	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: upd.Message.Chat.ID,
		Text:   text,
	}); err != nil {
		log.Printf("send: %v", err)
	}

}
