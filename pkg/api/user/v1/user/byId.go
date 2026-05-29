package user

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type UserByIdEndpoint struct {
	manager         baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User]
	userAuthManager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserAuth]
}

func NewUserByIdEndpoint(manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User], userAuthManager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserAuth]) UserByIdEndpoint {
	return UserByIdEndpoint{
		manager:         manager,
		userAuthManager: userAuthManager,
	}
}

type UserByIdResp struct {
	User     userModels.User
	UserAuth userModels.UserAuth
}

func (u UserByIdEndpoint) Handle(c *fiber.Ctx) error {
	var resp = &http.BaseResponse[UserByIdResp]{}
	id := types.ParseUUID(c.Params("id"))
	if id.IsNil() {
		return http.SendResponseWithError(c, fiber.StatusBadRequest, fmt.Errorf("uuid is nil"), resp)
	}

	err := u.manager.GetOneRetrieve(c.Context(), id, &resp.Data.User)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return http.SendResponseWithError(c, fiber.StatusNotFound, fmt.Errorf("err not found"), resp)
		}

		return http.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	records, err := u.userAuthManager.GetRecordsWithTail(c.Context(), "WHERE user_id = $1 AND users_auth.source_id = $2", id, userModels.Telegram)

	if len(records) > 0 && err == nil {
		resp.Data.UserAuth = *records[0]
	}

	resp.Success = true

	return http.SendResponse(c, 200, resp)

}
