package middleware

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/jwt"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/spf13/viper"
)

type AuthBy int

const (
	AuthorizationByInternal = iota
	AuthorizationByJWT
)

type JWTMiddlewareConfig struct {
	Bearer       bool
	Admin        bool
	OnlyInternal bool
	OnlySub      bool
}

func JWTAuthMiddleware(config JWTMiddlewareConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		bearer := c.Get("Authorization")
		if len(bearer) < 7 {
			return http.SendResponseWithoutResp(c, fiber.StatusUnauthorized, fmt.Errorf("error in bearer"))
		}

		jwtToken := bearer[7:]

		internalBearer := viper.GetString("app.bearer")

		if jwtToken == internalBearer {

			c.Locals("AuthBy", AuthorizationByInternal)
			c.Locals("UserId", types.NilUUID)
			c.Locals("IsAdmin", true)
			c.Locals("HasSubscription", false)

			return c.Next()
		}

		if config.OnlyInternal {
			return http.SendResponseWithoutResp(c, fiber.StatusForbidden, fmt.Errorf("StatusForbidden"))

		}

		jwtRetriever := jwt.DefaultJWTRetriever()

		claims, err := jwtRetriever.CheckJWT(jwtToken)
		if err != nil {
			return http.SendResponseWithoutResp(c, fiber.StatusForbidden, err)
		}

		if !config.Bearer && (!claims.IsAdmin && config.Admin) || (!claims.HasSubscription && config.OnlySub) || (claims.HasSubscription && config.OnlySub && claims.SubscriptionExtendAt.Before(time.Now())) {
			return http.SendResponseWithoutResp(c, fiber.StatusForbidden, fmt.Errorf("StatusForbidden"))
		}

		c.Locals("AuthBy", AuthorizationByJWT)
		c.Locals("UserId", claims.UserId)
		c.Locals("IsAdmin", claims.IsAdmin)
		if claims.HasSubscription && claims.SubscriptionExtendAt.After(time.Now()) {
			c.Locals("HasSubscription", true)
		} else {
			c.Locals("HasSubscription", false)

		}

		return c.Next()
	}
}

func HasUserSubscription(c *fiber.Ctx) bool {
	return c.Locals("HasSubscription").(bool)
}
