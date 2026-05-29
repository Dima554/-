package user

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type UserByTelegramEndpoint struct {
	manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User]
}

func NewUserByTelegramEndpoint(manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User]) UserByTelegramEndpoint {
	return UserByTelegramEndpoint{
		manager: manager,
	}
}

func (u UserByTelegramEndpoint) Handle(c *fiber.Ctx) error {
	var resp = &http.BaseResponse[userModels.User]{}
	id := c.Params("id")

	records, err := u.manager.GetRecordsWithTail(c.Context(), "INNER JOIN users_auth ON users.id = users_auth.user_id WHERE users_auth.source_id = $1 AND users_auth.social_id = $2", userModels.Telegram, id)
	if err != nil {
		return http.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	if len(records) <= 0 {
		return http.SendResponseWithError(c, fiber.StatusNotFound, fmt.Errorf("err not found"), resp)
	}

	resp.Data = *records[0]
	resp.Success = true

	return http.SendResponse(c, 200, resp)

}
