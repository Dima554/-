package user

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type CreateUserEndpoint struct {
	manager     baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User]
	authManager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserAuth]
}

func NewCreateUserEndpoint(manager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User], authManager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserAuth]) CreateUserEndpoint {
	return CreateUserEndpoint{
		manager:     manager,
		authManager: authManager,
	}
}

type CreateUserRequest struct {
	userModels.User
	TelegramId int64 `binding:"required" json:"telegram_id"`
}

func (C CreateUserEndpoint) Handle(c *fiber.Ctx) error {
	var req CreateUserRequest

	var resp = &http.BaseResponse[userModels.User]{}

	if err := c.BodyParser(&req); err != nil {
		return http.SendResponseWithError(c, fiber.StatusBadRequest, err, resp)
	}

	res, err := C.Process(c.Context(), req)
	if err != nil {
		return http.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Data = res
	resp.Success = true
	return http.SendResponse(c, fiber.StatusCreated, resp)
}

func (C CreateUserEndpoint) Process(ctx context.Context, req CreateUserRequest) (userModels.User, error) {
	req.ID = types.RandomUUIDV7()

	err := C.manager.CreateRetrieve(ctx, &req.User)
	if err != nil {
		return userModels.User{}, fmt.Errorf("failed to create user: %w", err)
	}

	err = C.authManager.CreateRetrieve(ctx, &userModels.UserAuth{
		ID:       types.RandomUUIDV7(),
		UserID:   req.ID,
		SourceID: userModels.Telegram,
		SocialID: strconv.FormatInt(req.TelegramId, 10),
	})

	if err != nil {
		return userModels.User{}, fmt.Errorf("failed to create user auth: %w", err)
	}

	return req.User, nil

}
