package handler

import (
	"errors"
	"log"
	"time"
	"token-golang/internal/authservice"
	"token-golang/internal/authservice/api/request"
	"token-golang/internal/authservice/service"
	"token-golang/pkg"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler interface {
	Login(c *fiber.Ctx) error
	Register(c *fiber.Ctx) error
	GetProtectedData(c *fiber.Ctx) error
}

type authHandler struct {
	authService service.AuthService
}

func NewAuthHandler(
	authService service.AuthService,
) AuthHandler {
	return &authHandler{
		authService: authService,
	}
}

func (h *authHandler) Login(c *fiber.Ctx) error {
	req, ok := c.Locals(authservice.Request).(request.LoginRequest)
	if !ok {
		log.Println("failed to get request")
		return c.Status(fiber.StatusBadRequest).JSON(pkg.NewErrorResponse(fiber.StatusBadRequest, errors.New("failed to get request")))
	}

	// Check if DPoP header is present
	dpopHeader := c.Get("DPoP")
	if dpopHeader != "" {
		// Use DPoP login
		resp, err := h.authService.LoginWithDPoP(req, dpopHeader)
		if err != nil {
			log.Println(err)
			return c.Status(err.StatusCode).JSON(err)
		}
		return c.Status(resp.StatusCode).JSON(resp)
	} else {
		// Use regular login
		resp, err := h.authService.Login(req)
		if err != nil {
			log.Println(err)
			return c.Status(err.StatusCode).JSON(err)
		}
		return c.Status(resp.StatusCode).JSON(resp)
	}
}

func (h *authHandler) Register(c *fiber.Ctx) error {
	req, ok := c.Locals(authservice.Request).(request.RegisterRequest)
	if !ok {
		log.Println("failed to get request")
		return c.Status(fiber.StatusBadRequest).JSON(pkg.ErrorResponse{
			StatusCode: fiber.StatusBadRequest,
			Error:      errors.New("failed to get request"),
			Message:    "failed to get request",
		})
	}

	resp, err := h.authService.Register(req)
	if err != nil {
		return c.Status(err.StatusCode).JSON(err)
	}

	return c.Status(resp.StatusCode).JSON(resp)
}

// GetProtectedData is a protected endpoint that requires DPoP authentication
func (h *authHandler) GetProtectedData(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	return c.JSON(fiber.Map{
		"message":     "This is protected data accessible only with valid DPoP proof",
		"user_id":     userID,
		"timestamp":   time.Now(),
		"status_code": fiber.StatusOK,
	})
}
