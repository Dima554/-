package product

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	orderModels "github.com/skakunma/FishermanTrail/pkg/models/order"
)

type ProductsManager interface {
	GetAllProducts(ctx context.Context, query string, limit int64, offset int64, hasSub bool) ([]orderModels.Product, error)
}
type AllProductsEndpoint struct {
	manager ProductsManager
}

type AllProductsRequest struct {
	Limit  int64  `json:"limit" default:"20"`
	Offset int64  `json:"offset" default:"0"`
	Query  string `json:"query"`
}

func NewAllProductsEndpoint(manager ProductsManager) AllProductsEndpoint {
	return AllProductsEndpoint{
		manager: manager,
	}
}

func (a AllProductsEndpoint) Handle(c *fiber.Ctx) error {
	var req AllProductsRequest
	var resp = &http.BaseResponse[[]orderModels.Product]{}

	if err := c.BodyParser(&req); err != nil {
		return http.SendResponseWithError(c, fiber.StatusBadRequest, err, resp)
	}

	if req.Limit > 20 {
		req.Limit = 20
	}

	models, err := a.Process(c.Context(), req, middleware.HasUserSubscription(c))
	if err != nil {
		return http.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Success = true
	resp.Data = models

	return http.SendResponse(c, fiber.StatusOK, resp)
}

func (a AllProductsEndpoint) Process(ctx context.Context, req AllProductsRequest, hasSub bool) ([]orderModels.Product, error) {
	records, err := a.manager.GetAllProducts(ctx, req.Query, req.Limit, req.Offset, hasSub)
	if err != nil {
		return nil, fmt.Errorf("error in get products: %w", err)
	}

	return records, nil
}
