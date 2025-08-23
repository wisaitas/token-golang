package validate

import (
	"token-golang/internal/authservice"
	"token-golang/internal/authservice/api/request"
	"token-golang/pkg"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AuthValidate interface {
	Login(c *fiber.Ctx) error
	Register(c *fiber.Ctx) error
}

type authValidate struct {
	validator *validator.Validate
}

func NewAuthValidate(
	validator *validator.Validate,
) AuthValidate {
	return &authValidate{
		validator: validator,
	}
}

func (v *authValidate) Login(c *fiber.Ctx) error {
	req := request.LoginRequest{}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(pkg.NewErrorResponse(fiber.StatusBadRequest, err))
	}

	if err := v.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(pkg.NewErrorResponse(fiber.StatusBadRequest, err))
	}

	c.Locals(authservice.Request, req)
	return c.Next()
}

func (v *authValidate) Register(c *fiber.Ctx) error {
	req := request.RegisterRequest{}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(pkg.NewErrorResponse(fiber.StatusBadRequest, err))
	}

	if err := v.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(pkg.NewErrorResponse(fiber.StatusBadRequest, err))
	}

	c.Locals(authservice.Request, req)
	return c.Next()
}
