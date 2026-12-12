// Package restapi
package restapi

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/go-delivery/pkg/logger"
)

func NewRouter(log logger.Interface, app *fiber.App) {
	apiGroup := app.Group("/api")

	apiGroup.Get("/ping", func(ctx fiber.Ctx) error {
		return ctx.SendString("pong!")
	})
}
