package handlers

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// HandleUnknown responds to any unrecognised message.
func HandleUnknown(api *tgbotapi.BotAPI, update tgbotapi.Update) {
	if update.Message == nil {
		return
	}
	msg := tgbotapi.NewMessage(update.Message.Chat.ID,
		"Я не понимаю эту команду. Используйте /start, чтобы начать.")
	_, _ = api.Send(msg)
}
