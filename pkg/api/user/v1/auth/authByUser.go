package auth

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/jwt"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type AuthByUserEndpoint struct {
	manager      baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User]
	jwtRetriever *jwt.JWTRetriever
}

func NewAuthByUserEndpoint(manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User], jwtRetriever *jwt.JWTRetriever) AuthByUserEndpoint {
	return AuthByUserEndpoint{
		manager:      manager,
		jwtRetriever: jwtRetriever,
	}
}

type AuthByUserRequest struct {
	UserId               types.UUID `json:"user_id"`
	HasSubscription      bool       `json:"has_subscription"`
	ExtendSubscriptionAt time.Time  `json:"extend_subscription_at"`
}

func (a AuthByUserEndpoint) Handle(c *fiber.Ctx) error {
	var req AuthByUserRequest
	var resp = &http.BaseResponse[string]{}

	if c.BodyParser(&req) != nil {
		return c.Status(fiber.StatusBadRequest).Send([]byte("Bad request"))
	}

	data, err := a.Process(c.Context(), req)
	if err != nil {
		return http.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Data = data
	resp.Success = true
	return http.SendResponse(c, fiber.StatusOK, resp)
}

func (a AuthByUserEndpoint) Process(ctx context.Context, req AuthByUserRequest) (string, error) {
	var user userModels.User
	err := a.manager.GetOneRetrieve(ctx, req.UserId, &user)
	if err != nil {
		return "", err
	}

	return a.jwtRetriever.GenerateJWT(jwt.Claims{
		UserId:               req.UserId,
		IsAdmin:              user.IsAdmin,
		HasSubscription:      req.HasSubscription,
		SubscriptionExtendAt: req.ExtendSubscriptionAt,
	})
}
