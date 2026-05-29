package auth

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/user"
)

type TelegramAuthEndpoint struct {
	manager *user.TelegramAuthManager
}

func NewTelegramAuthEndpoint(manager *user.TelegramAuthManager) TelegramAuthEndpoint {
	return TelegramAuthEndpoint{
		manager: manager,
	}
}

func (t TelegramAuthEndpoint) Handle(c *fiber.Ctx) error {
	var req user.TelegramAuthRequest
	var resp = &http.BaseResponse[string]{}

	if err := c.BodyParser(&req); err != nil {
		return http.SendResponseWithError(c, fiber.StatusBadRequest, err, resp)
	}

	jwt, err := t.manager.Auth(c.Context(), req)
	if err != nil {
		return http.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Data = jwt
	resp.Success = true

	return http.SendResponse(c, fiber.StatusOK, resp)
}
