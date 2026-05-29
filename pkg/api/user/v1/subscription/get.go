package subscription

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	helpersHttp "github.com/skakunma/FishermanTrail/pkg/helpers/http"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type GetSubscriptionEndpoint struct {
	manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserSubscription]
}

func NewGetSubscriptionEndpoint(manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserSubscription]) GetSubscriptionEndpoint {
	return GetSubscriptionEndpoint{manager: manager}
}

func (e GetSubscriptionEndpoint) Handle(c *fiber.Ctx) error {
	var resp = &helpersHttp.BaseResponse[userModels.UserSubscription]{}

	userID := types.ParseUUID(c.Params("id"))
	if userID.IsNil() {
		return helpersHttp.SendResponseWithError(c, fiber.StatusBadRequest, fmt.Errorf("invalid user id"), resp)
	}

	records, err := e.manager.GetRecordsWithTail(c.Context(),
		"WHERE user_id = $1 ORDER BY exparation_date DESC LIMIT 1", userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return helpersHttp.SendResponseWithError(c, fiber.StatusNotFound, fmt.Errorf("subscription not found"), resp)
		}
		return helpersHttp.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	if len(records) == 0 {
		return helpersHttp.SendResponseWithError(c, fiber.StatusNotFound, fmt.Errorf("subscription not found"), resp)
	}

	resp.Data = *records[0]
	resp.Success = true
	return helpersHttp.SendResponse(c, fiber.StatusOK, resp)
}
