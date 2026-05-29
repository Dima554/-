package order

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	orderModels "github.com/skakunma/FishermanTrail/pkg/models/order"
	"github.com/skakunma/FishermanTrail/pkg/order"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

func OrderGroup(r fiber.Router) {
	g := r.Group(`order`)

	g.Use(middleware.JWTAuthMiddleware(middleware.JWTMiddlewareConfig{
		Admin:   true,
		Bearer:  true,
		OnlySub: false,
	}))
	g.Post(``, NewCreateOrderEndpoint(order.DefaultCreateOrderManager()).Handle)

	internal := g.Group(`internal`)
	internal.Use(middleware.JWTAuthMiddleware(middleware.JWTMiddlewareConfig{
		OnlyInternal: true,
	}))

	confirmEndpoint := NewConfirmOrderEndpoint(
		baseUniversalManager.NewUniversalManager[types.UUID, *orderModels.Order](store.GetMasterDB(), store.GetSlaveDB(), orderModels.OrderTable, nil),
		baseUniversalManager.NewUniversalManager[types.UUID, *orderModels.OrderProduct](store.GetMasterDB(), store.GetSlaveDB(), orderModels.OrderProductTable, nil),
	)
	internal.Post(`confirm`, confirmEndpoint.Handle)
}
