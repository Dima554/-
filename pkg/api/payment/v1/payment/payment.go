package payment

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	paymentModels "github.com/skakunma/FishermanTrail/pkg/models/payment"
	"github.com/skakunma/FishermanTrail/pkg/payment"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

func PaymentGroup(r fiber.Router) {
	g := r.Group(`payment`)

	manager := baseUniversalManager.NewUniversalManager[types.UUID, *paymentModels.Payment](store.GetMasterDB(), store.GetSlaveDB(), paymentModels.PaymentTable, nil)

	webhookGroup := g.Group(`webhook`)

	webhookGroup.Post(`tbank`, NewWebhookTBankPaymentEndpoint(payment.DefaultTBankWebhookManager()).Handle)

	internal := g.Group(`internal`)

	internal.Use(middleware.JWTAuthMiddleware(
		middleware.JWTMiddlewareConfig{
			OnlyInternal: true,
		}))

	internal.Post(`init`, NewInitPaymentEndpoint(manager, payment.DefaultTbankCreateLinkManager().CreateLink).Handle)
}
