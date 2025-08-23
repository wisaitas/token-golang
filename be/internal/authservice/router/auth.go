package router

import (
	"token-golang/internal/authservice/handler"
	"token-golang/internal/authservice/validate"

	"github.com/gofiber/fiber/v2"
)

func NewAuthRouter(
	router fiber.Router,
	validate validate.AuthValidate,
	handler handler.AuthHandler,
) {
	authRouter := router.Group("/auth")

	authRouter.Post("/login", validate.Login, handler.Login)
	authRouter.Post("/register", validate.Register, handler.Register)
}
