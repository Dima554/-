package user

import (
	"github.com/gofiber/fiber/v2"
	v1 "github.com/skakunma/FishermanTrail/pkg/api/user/v1"
)

func LoadAllApi(r fiber.Router) {
	v1.LoadAllV1(r)
}
