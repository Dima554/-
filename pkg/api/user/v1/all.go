package v1

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/api/user/v1/auth"
	"github.com/skakunma/FishermanTrail/pkg/api/user/v1/user"
)

func LoadAllV1(r fiber.Router) {
	v1 := r.Group(`v1`)
	auth.AuthGroup(v1)
	user.UserGroup(v1)
}
