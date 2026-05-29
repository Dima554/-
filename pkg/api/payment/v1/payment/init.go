package payment

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	paymentModels "github.com/skakunma/FishermanTrail/pkg/models/payment"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type PaymentLinkGeneratorFunc func(ctx context.Context, payment *paymentModels.Payment) (string, error)
type InitPaymentEndpoint struct {
	manager              baseUniversalManager.UniversalManagerInterface[types.UUID, *paymentModels.Payment]
	paymentLinkGenerator map[paymentModels.PaymentMethodId]PaymentLinkGeneratorFunc
}

func NewInitPaymentEndpoint(manager baseUniversalManager.UniversalManagerInterface[types.UUID, *paymentModels.Payment], TBankGenerator PaymentLinkGeneratorFunc) *InitPaymentEndpoint {
	return &InitPaymentEndpoint{
		manager: manager,
		paymentLinkGenerator: map[paymentModels.PaymentMethodId]PaymentLinkGeneratorFunc{
			paymentModels.TBank: TBankGenerator,
		},
	}
}

func (e *InitPaymentEndpoint) Handle(c *fiber.Ctx) error {
	var req paymentModels.Payment
	var resp = &http.BaseResponse[string]{}
	if err := c.BodyParser(&req); err != nil {
		return http.SendResponseWithError(c, fiber.StatusBadRequest, err, resp)
	}

	paymentLink, err := e.Process(c.Context(), req)
	if err != nil {
		return http.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Success = true
	resp.Data = paymentLink

	return http.SendResponse(c, fiber.StatusOK, resp)
}

func (e *InitPaymentEndpoint) Process(ctx context.Context, req paymentModels.Payment) (string, error) {
	req.ID = types.RandomUUIDV7()
	req.CreatedAt = time.Now()
	req.UpdatedAt = time.Now()
	req.Status = paymentModels.PaymentStatusNew

	if err := e.manager.CreateRetrieve(ctx, &req); err != nil {
		return "", err
	}

	link, err := e.paymentLinkGenerator[req.PaymentMethodID](ctx, &req)
	if err != nil {
		return "", err
	}

	if req.TBankPaymentId != "" {
		_ = e.manager.UpdateRecords(ctx, "tbank_payment_id", req.TBankPaymentId, []types.UUID{req.ID})
	}

	return link, nil
}
