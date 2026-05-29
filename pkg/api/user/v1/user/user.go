package user

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/api/user/v1/subscription"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

func UserGroup(r fiber.Router) {
	g := r.Group(`user`)

	internal := g.Group(`internal`)
	internal.Use(middleware.JWTAuthMiddleware(middleware.JWTMiddlewareConfig{OnlyInternal: true}))

	userManager := baseUniversalManager.NewUniversalManager[types.UUID, *userModels.User](store.GetMasterDB(), store.GetSlaveDB(), userModels.UserTable, nil)
	userAuthManager := baseUniversalManager.NewUniversalManager[types.UUID, *userModels.UserAuth](store.GetMasterDB(), store.GetSlaveDB(), userModels.UserAuthTable, nil)
	internal.Post(`create`, NewCreateUserEndpoint(userManager, userAuthManager).Handle)

	subManager := baseUniversalManager.NewUniversalManager[types.UUID, *userModels.UserSubscription](store.GetMasterDB(), store.GetSlaveDB(), userModels.UserSubscriptionTable, nil)
	internal.Post(`subscription`, subscription.NewCreateSubscriptionEndpoint(subManager).Handle)
	internal.Get(`/:id/subscription`, subscription.NewGetSubscriptionEndpoint(subManager).Handle)

	internal.Get(`/:id`, NewUserByIdEndpoint(userManager, userAuthManager).Handle)
	internal.Get(`by-telegram-id/:id`, NewUserByTelegramEndpoint(userManager).Handle)
}
