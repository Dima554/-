package v1

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/api/payment/v1/payment"
)

func LoadAllV1(r fiber.Router) {
	v1 := r.Group(`v1`)

	payment.PaymentGroup(v1)
}
