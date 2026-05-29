package handlers

import (
	"context"
	"strings"
	"time"
	"unicode"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	botClients "github.com/skakunma/FishermanTrail/pkg/bot/clients"
	"github.com/skakunma/FishermanTrail/pkg/bot/state"
	amoCRM "github.com/skakunma/FishermanTrail/pkg/clients/amoCRM"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/spf13/viper"
)

// HandleContact handles a message containing a contact (phone share).
func HandleContact(
	api *tgbotapi.BotAPI,
	update tgbotapi.Update,
	sm *state.StateManager,
	userCli *botClients.UserClient,
	orderCli *botClients.OrderClient,
	amoCli *amoCRM.Service,
) {
	msg := update.Message
	chatID := msg.Chat.ID
	telegramID := msg.From.ID
	contact := msg.Contact

	phoneRaw := contact.PhoneNumber
	firstName := contact.FirstName
	lastName := contact.LastName

	// Remove ReplyKeyboard
	remove := tgbotapi.NewMessage(chatID, "Обрабатываю...")
	remove.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	_, _ = api.Send(remove)

	phone := formatPhone(phoneRaw)

	userIdChan := make(chan types.UUID, 1)

	// Create user in background
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		id, err := userCli.CreateUser(ctx, botClients.CreateUserRequest{
			Username:   msg.From.UserName,
			FirstName:  firstName,
			SecondName: lastName,
			Phone:      phone,
			Status:     "active",
			TelegramID: telegramID,
		})
		if err != nil {
			if logger.Logger != nil {
				logger.Logger.Errorf("HandleContact: CreateUser: %v", err)
			}
		}
		userIdChan <- id
	}()

	// AmoCRM in background
	var leadID int64
	leadCh := make(chan int64, 1)
	go func() {
		ctx := context.Background()
		contactID, err := amoCli.FindOrCreateContact(ctx, firstName, lastName, phone)
		if err != nil {
			if logger.Logger != nil {
				logger.Logger.Warn().Msgf("HandleContact: amoCRM.CreateContact: %v", err)
			}
			leadCh <- 0
			return
		}

		lID, err := amoCli.CreateLead(ctx, "Подписка", viper.GetInt64("services.amo_crm.subscribe_price"), contactID)
		if err != nil {
			if logger.Logger != nil {
				logger.Logger.Warn().Msgf("HandleContact: amoCRM.CreateLead: %v", err)
			}
			leadCh <- 0
			return
		}

		leadCh <- lID
	}()

	userId := <-userIdChan
	// Create subscription order
	subscriptionID := viper.GetString("bot.subscription_id")
	paymentLink, err := orderCli.CreateSubscriptionOrder(context.Background(), subscriptionID, userId)
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("HandleContact: CreateSubscriptionOrder: %v", err)
		}
		errMsg := tgbotapi.NewMessage(chatID, "Произошла ошибка при создании заказа. Попробуйте позже.")
		_, _ = api.Send(errMsg)
		return
	}

	// Wait for lead ID (non-blocking after order is done)
	select {
	case leadID = <-leadCh:
	case <-time.After(5 * time.Second):
		leadID = 0
	}

	// Update lead status in background
	if leadID != 0 {
		go func(lID int64) {
			ctx := context.Background()
			if err := amoCli.UpdateLeadStatus(ctx, lID, amoCRM.AmoStatusLinkSent); err != nil {
				if logger.Logger != nil {
					logger.Logger.Warn().Msgf("HandleContact: amoCRM.UpdateLeadStatus: %v", err)
				}
			}
		}(leadID)
	}

	// Send payment message
	err = sendPaymentLink(api, chatID, paymentLink)
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("HandleContact: sendPaymentLink: %v", err)
		}
	}

	// Persist state
	now := time.Now()
	sm.Set(telegramID, state.UserState{
		Step:        state.StepWaitingPayment,
		LeadID:      leadID,
		PaymentLink: paymentLink,
		LinkSentAt:  now,
	})
}

// formatPhone normalises a phone number to 7XXXXXXXXXX format.
func formatPhone(raw string) string {
	// Remove all non-digit characters
	var builder strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			builder.WriteRune(r)
		}
	}
	digits := builder.String()

	// Replace leading 8 with 7
	if strings.HasPrefix(digits, "8") {
		digits = "7" + digits[1:]
	}

	return digits
}
