package handlers

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/gofiber/fiber/v2"
	botClients "github.com/skakunma/FishermanTrail/pkg/bot/clients"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/skakunma/FishermanTrail/pkg/types"
)

type PushRequest struct {
	UserID string `json:"user_id"`
	Text   string `json:"text"`
}

// PushHandler sends a Telegram push notification to the given user.
func PushHandler(api *tgbotapi.BotAPI, userCli *botClients.UserClient) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req PushRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		userID := types.ParseUUID(req.UserID)

		telegramID, err := userCli.GetTelegramIDByUserID(c.Context(), userID)
		if err != nil {
			if logger.Logger != nil {
				logger.Logger.Errorf("PushHandler: GetTelegramIDByUserID: %v", err)
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get telegram id"})
		}

		text := req.Text
		if text == "" {
			text = "Ваш заказ подтверждён!"
		}

		msg := tgbotapi.NewMessage(telegramID, text)
		if _, err := api.Send(msg); err != nil {
			if logger.Logger != nil {
				logger.Logger.Errorf("PushHandler: api.Send: %v", err)
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to send message"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true})
	}
}
