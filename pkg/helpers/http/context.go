package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/types"
)

func GetFromContext[V any](ctx *fiber.Ctx, key string) (V, bool) {
	val := ctx.Locals(key)
	res, ok := val.(V)
	if !ok {
		return res, false
	}

	return res, true
}

func GetUserIdFromContext(ctx *fiber.Ctx) types.UUID {
	userId, ok := GetFromContext[types.UUID](ctx, "UserId")
	if !ok {
		return types.NilUUID
	}
	return userId
}
