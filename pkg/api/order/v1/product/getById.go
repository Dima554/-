package product

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	helpersHttp "github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	orderModels "github.com/skakunma/FishermanTrail/pkg/models/order"
)

type ProductRetriever interface {
	RetrieveProduct(ctx context.Context, productId string, hasSub bool) (*orderModels.Product, error)
}

type GetProductByIdEndpoint struct {
	manager ProductRetriever
}

func NewGetProductByIdEndpoint(manager ProductRetriever) GetProductByIdEndpoint {
	return GetProductByIdEndpoint{manager: manager}
}

func (g GetProductByIdEndpoint) Handle(c *fiber.Ctx) error {
	id := c.Params("id")
	var resp = &helpersHttp.BaseResponse[*orderModels.Product]{}

	if id == "" {
		return helpersHttp.SendResponseWithError(c, fiber.StatusBadRequest, fmt.Errorf("id is required"), resp)
	}

	product, err := g.manager.RetrieveProduct(c.Context(), id, middleware.HasUserSubscription(c))
	if err != nil {
		return helpersHttp.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Data = product
	resp.Success = true

	return helpersHttp.SendResponse(c, fiber.StatusOK, resp)
}
