package app

import (
	appRouter "token-golang/internal/authservice/router"

	"github.com/gofiber/fiber/v2"
)

func newRouter(
	app *fiber.App,
	validate *validate,
	middleware *middleware,
	handler *handler,
) {
	apiRouter := app.Group("/api/v1")

	appRouter.NewAuthRouter(apiRouter, validate.authValidate, handler.authHandler)

	protectedRouter := apiRouter.Group("/protected")
	protectedRouter.Use(middleware.dpopMiddleware.RequireDPoP)

	protectedRouter.Get("/test", handler.authHandler.GetProtectedData)
}
