package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/skakunma/FishermanTrail/pkg/logger"
)

type ResponseInterface interface {
	SetError(err error)
	SetSuccess(bool bool)
}

func SendResponseWithError(c *fiber.Ctx, statusCode int, err error, resp ResponseInterface) error {
	logger.Logger.Errorf("[%s] Error in request: %s", string(c.Request().URI().Path()), err)

	resp.SetError(err)
	resp.SetSuccess(false)

	return c.Status(statusCode).JSON(resp)
}

func SendResponse(c *fiber.Ctx, statusCode int, resp ResponseInterface) error {
	resp.SetSuccess(true)

	return c.Status(statusCode).JSON(resp)
}

func SendResponseWithoutResp(c *fiber.Ctx, statusCode int, err error) error {
	logger.Logger.Errorf("[%s] Error in request: %s", string(c.Request().URI().Path()), err)

	return c.Status(statusCode).JSON(struct {
		Error error `json:"error"`
	}{
		Error: err,
	})
}
