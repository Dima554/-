package v1

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/api/order/v1/amo"
	"github.com/skakunma/FishermanTrail/pkg/api/order/v1/order"
	"github.com/skakunma/FishermanTrail/pkg/api/order/v1/product"
)

func LoadAllV1(r fiber.Router) {
	v1 := r.Group(`v1`)

	product.ProductGroup(v1)
	order.OrderGroup(v1)
	amo.AmoGroup(v1)
}
