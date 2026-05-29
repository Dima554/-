package handlers

import (
	"context"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/gofiber/fiber/v2"
	botClients "github.com/skakunma/FishermanTrail/pkg/bot/clients"
	"github.com/skakunma/FishermanTrail/pkg/bot/state"
	amoCRM "github.com/skakunma/FishermanTrail/pkg/clients/amoCRM"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/spf13/viper"
)

// ActivateRequest is the body for POST /internal/subscription/activate.
type ActivateRequest struct {
	UserID  string `json:"user_id"`
	OrderID string `json:"order_id"`
}

// ActivateHandler returns a Fiber handler for subscription activation.
func ActivateHandler(
	api *tgbotapi.BotAPI,
	sm *state.StateManager,
	userCli *botClients.UserClient,
	amoCli *amoCRM.Service,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req ActivateRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		userID := types.ParseUUID(req.UserID)

		telegramID, err := userCli.GetTelegramIDByUserID(c.Context(), userID)
		if err != nil {
			if logger.Logger != nil {
				logger.Logger.Errorf("ActivateHandler: GetTelegramIDByUserID: %v", err)
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get telegram id"})
		}

		if err := userCli.CreateSubscription(c.Context(), userID); err != nil {
			if logger.Logger != nil {
				logger.Logger.Errorf("ActivateHandler: CreateSubscription: %v", err)
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create subscription"})
		}

		// Send welcome message
		clubLink := viper.GetString("bot.club_invite_link")
		welcomeText := "🎉 Добро пожаловать в клуб Тропа Рыбака!\nДоступ открыт. Нажмите кнопку ниже, чтобы войти."
		welcomeMsg := tgbotapi.NewMessage(telegramID, welcomeText)
		welcomeMsg.ParseMode = "Markdown"
		welcomeMsg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonURL("Открыть клуб →", clubLink),
			),
		)
		_, _ = api.Send(welcomeMsg)

		// Get lead ID from state
		var leadID int64
		if s, ok := sm.Get(telegramID); ok {
			leadID = s.LeadID
		}

		// AmoCRM update in background
		if leadID != 0 {
			go func(lID int64) {
				ctx := context.Background()
				if err := amoCli.UpdateLeadStatus(ctx, lID, amoCRM.AmoStatusPaid); err != nil {
					if logger.Logger != nil {
						logger.Logger.Warn().Msgf("ActivateHandler: amoCRM.UpdateLeadStatus: %v", err)
					}
				}
				if err := amoCli.AddNoteToLead(ctx, lID, "Оплата подтверждена. Доступ выдан."); err != nil {
					if logger.Logger != nil {
						logger.Logger.Warn().Msgf("ActivateHandler: amoCRM.AddNoteToLead: %v", err)
					}
				}
			}(leadID)
		}

		// Update state to paid
		now := time.Now()
		var existing state.UserState
		if s, ok := sm.Get(telegramID); ok {
			existing = s
		}
		existing.Step = state.StepPaid
		existing.OrderID = req.OrderID
		existing.PaidAt = &now
		sm.Set(telegramID, existing)

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true})
	}
}
