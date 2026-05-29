package handlers

import (
	"context"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/skakunma/FishermanTrail/pkg/bot/clients"
	"github.com/skakunma/FishermanTrail/pkg/bot/state"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/spf13/viper"
)


// HandleCallback handles inline keyboard callback queries.
func HandleCallback(api *tgbotapi.BotAPI, update tgbotapi.Update, sm *state.StateManager, userCli *clients.UserClient, orderCli *clients.OrderClient) {
	query := update.CallbackQuery
	chatID := query.Message.Chat.ID
	telegramID := query.From.ID

	// Acknowledge the callback query
	_, _ = api.Request(tgbotapi.NewCallback(query.ID, ""))

	if query.Data == "enter_club" {
		s, _ := sm.Get(telegramID)
		s.Step = state.StepWaitingPhone
		sm.Set(telegramID, s)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
		defer cancel()

		var msg tgbotapi.MessageConfig
		user, _ := userCli.GetUserByTelegramId(ctx, chatID)

		if user.ID.IsNil() || user.Phone == "" {
			keyboard := tgbotapi.NewReplyKeyboard(
				tgbotapi.NewKeyboardButtonRow(
					tgbotapi.NewKeyboardButtonContact("📱 Отправить номер телефона"),
				),
			)

			keyboard.OneTimeKeyboard = true
			keyboard.ResizeKeyboard = true

			msg = tgbotapi.NewMessage(chatID, "Чтобы открыть доступ к клубу, отправьте номер телефона")
			msg.ParseMode = "Markdown"
			msg.ReplyMarkup = keyboard
		} else {
			subscriptionID := viper.GetString("bot.subscription_id")
			paymentLink, err := orderCli.CreateSubscriptionOrder(context.Background(), subscriptionID, user.ID)
			if err != nil {
				if logger.Logger != nil {
					logger.Logger.Errorf("HandleContact: CreateSubscriptionOrder: %v", err)
				}
				errMsg := tgbotapi.NewMessage(chatID, "Произошла ошибка при создании заказа. Попробуйте позже.")
				_, _ = api.Send(errMsg)
				return
			}
			now := time.Now()
			s.Step = state.StepWaitingPayment
			s.PaymentLink = paymentLink
			s.LinkSentAt = now
			s.RemindersSent = 0
			sm.Set(telegramID, s)

			err = sendPaymentLink(api, chatID, paymentLink)
			if err != nil {
				if logger.Logger != nil {
					logger.Logger.Errorf("HandleContact: sendPaymentLink: %v", err)
				}
			}
			return
		}
		_, _ = api.Send(msg)
	}
}
