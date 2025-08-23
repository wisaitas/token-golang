package app

import (
	"token-golang/internal/authservice"
	appMiddleware "token-golang/internal/authservice/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type middleware struct {
	dpopMiddleware *appMiddleware.DPoPMiddleware
}

func newMiddleware(app *fiber.App) *middleware {
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
	}))
	app.Use(logger.New())
	return &middleware{
		dpopMiddleware: appMiddleware.NewDPoPMiddleware(authservice.ENV.JWT.Secret),
	}
}
