package payment

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/payment"
)

type WebhookTBankPaymentEndpoint struct {
	manager *payment.TBankWebhookManager
}

func NewWebhookTBankPaymentEndpoint(manager *payment.TBankWebhookManager) WebhookTBankPaymentEndpoint {
	return WebhookTBankPaymentEndpoint{
		manager: manager,
	}
}

func (e WebhookTBankPaymentEndpoint) Handle(c *fiber.Ctx) error {
	var req payment.WebhookTBankPaymentRequest

	if err := c.BodyParser(&req); err != nil {
		return http.SendResponseWithoutResp(c, fiber.StatusBadRequest, err)
	}

	err := e.Process(c.Context(), req)
	if err != nil {
		if errors.Is(err, payment.ErrForbidden) {
			return c.Status(403).Send([]byte("403"))
		}
		return http.SendResponseWithoutResp(c, fiber.StatusInternalServerError, err)
	}

	return c.Status(200).Send([]byte("OK"))
}

func (e WebhookTBankPaymentEndpoint) Process(ctx context.Context, req payment.WebhookTBankPaymentRequest) error {
	return e.manager.Handle(ctx, req)
}
