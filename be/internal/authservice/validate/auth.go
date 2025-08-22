package validate

import (
	"token-golang/internal/authservice/api/request"

	"github.com/go-playground/validator"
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
		return err
	}

	if err := v.validator.Struct(&req); err != nil {
		return err
	}

	c.Locals("req", req)
	return c.Next()
}

func (v *authValidate) Register(c *fiber.Ctx) error {
	req := request.RegisterRequest{}

	if err := c.BodyParser(&req); err != nil {
		return err
	}

	if err := v.validator.Struct(&req); err != nil {
		return err
	}

	c.Locals("req", req)
	return c.Next()
}
