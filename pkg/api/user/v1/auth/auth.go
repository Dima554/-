package auth

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/jwt"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
	"github.com/skakunma/FishermanTrail/pkg/user"
)

func AuthGroup(r fiber.Router) {
	g := r.Group(`auth`)

	g.Post(`telegram`, NewTelegramAuthEndpoint(user.DefaultTelegramAuthManager()).Handle)

	internal := g.Group(`internal`)
	internal.Use(middleware.JWTAuthMiddleware(
		middleware.JWTMiddlewareConfig{
			OnlyInternal: true,
		},
	))

	internal.Post(`auth-by-user`, NewAuthByUserEndpoint(baseUniversalManager.NewUniversalManager[types.UUID, *userModels.User](store.GetMasterDB(), store.GetSlaveDB(), userModels.UserTable, nil), jwt.DefaultJWTRetriever()).Handle)
}
