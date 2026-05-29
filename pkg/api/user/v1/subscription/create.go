package subscription

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	helpersHttp "github.com/skakunma/FishermanTrail/pkg/helpers/http"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type CreateSubscriptionEndpoint struct {
	manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserSubscription]
}

func NewCreateSubscriptionEndpoint(manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserSubscription]) CreateSubscriptionEndpoint {
	return CreateSubscriptionEndpoint{manager: manager}
}

type CreateSubscriptionRequest struct {
	UserID         types.UUID `json:"user_id" binding:"required"`
	ExpirationDate *time.Time `json:"expiration_date"`
}

func (e CreateSubscriptionEndpoint) Handle(c *fiber.Ctx) error {
	var req CreateSubscriptionRequest
	var resp = &helpersHttp.BaseResponse[userModels.UserSubscription]{}

	if err := c.BodyParser(&req); err != nil {
		return helpersHttp.SendResponseWithError(c, fiber.StatusBadRequest, err, resp)
	}

	result, err := e.Process(c.Context(), req)
	if err != nil {
		return helpersHttp.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Data = result
	resp.Success = true
	return helpersHttp.SendResponse(c, fiber.StatusCreated, resp)
}

func (e CreateSubscriptionEndpoint) Process(ctx context.Context, req CreateSubscriptionRequest) (userModels.UserSubscription, error) {
	expiration := time.Now().AddDate(0, 1, 0) // по умолчанию 1 месяц
	if req.ExpirationDate != nil {
		expiration = *req.ExpirationDate
	}

	sub := &userModels.UserSubscription{
		ID:             types.RandomUUIDV7(),
		UserID:         req.UserID,
		ExparationDate: expiration,
	}

	if err := e.manager.CreateRetrieve(ctx, sub); err != nil {
		return userModels.UserSubscription{}, err
	}

	return *sub, nil
}
