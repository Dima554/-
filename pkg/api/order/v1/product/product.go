package product

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/clients/mySklad"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
)

func ProductGroup(r fiber.Router) {
	g := r.Group(`product`)

	msClient := mySklad.NewService()

	g.Use(middleware.JWTAuthMiddleware(middleware.JWTMiddlewareConfig{
		Admin:   true,
		Bearer:  true,
		OnlySub: false,
	}))

	g.Post(`all`, NewAllProductsEndpoint(msClient).Handle)
	g.Get(`:id`, NewGetProductByIdEndpoint(msClient).Handle)
}
