package payment

import (
	"github.com/gofiber/fiber/v2"
	v1 "github.com/skakunma/FishermanTrail/pkg/api/payment/v1"
)

func LoadAllApi(r fiber.Router) {
	v1.LoadAllV1(r)
}
