package order

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	orderModels "github.com/skakunma/FishermanTrail/pkg/models/order"
	"github.com/skakunma/FishermanTrail/pkg/order"
	"github.com/skakunma/FishermanTrail/pkg/types"
)

type CreateOrderEndpoint struct {
	manager *order.CreateOrderManager
}

func NewCreateOrderEndpoint(manager *order.CreateOrderManager) CreateOrderEndpoint {
	return CreateOrderEndpoint{
		manager: manager,
	}
}

func (C CreateOrderEndpoint) Handle(c *fiber.Ctx) error {
	var req []orderModels.ProductQuantity
	var resp = &http.BaseResponse[string]{}

	if err := c.BodyParser(&req); err != nil {
		return http.SendResponseWithError(c, fiber.StatusBadRequest, err, resp)
	}

	userId := http.GetUserIdFromContext(c)
	if userId.IsNil() {
		userId = types.ParseUUID(c.Query("userId"))
	}
	link, err := C.Process(c.Context(), userId, req, middleware.HasUserSubscription(c))
	if err != nil {
		return http.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Data = link
	resp.Success = true

	return http.SendResponse(c, fiber.StatusCreated, resp)
}

func (C CreateOrderEndpoint) Process(ctx context.Context, userId types.UUID, productsIds []orderModels.ProductQuantity, hasSub bool) (string, error) {
	return C.manager.CreateOrder(ctx, productsIds, userId, hasSub)
}
