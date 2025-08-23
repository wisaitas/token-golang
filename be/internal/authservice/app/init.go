package app

import (
	"fmt"
	"log"
	"token-golang/internal/authservice"
	"token-golang/pkg"

	"github.com/caarlos0/env/v11"
	"github.com/gofiber/fiber/v2"
)

func init() {
	if err := env.Parse(&authservice.ENV); err != nil {
		log.Fatalf("Failed to parse environment variables: %v", err)
	}
}

type App struct {
	App    *fiber.App
	client *client
}

func New() *App {
	client := newClient()

	app := fiber.New()

	validate := newValidate()
	middleware := newMiddleware(app)
	repository := newRepository(client)
	service := newService(repository)
	handler := newHandler(service)
	newRouter(app, validate, middleware, handler)

	return &App{
		App:    app,
		client: client,
	}
}

func (a *App) Run() {
	if err := a.App.Listen(fmt.Sprintf(":%s", authservice.ENV.Server.Port)); err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
}

func (a *App) Close() {
	if err := pkg.CloseDB(a.client.db); err != nil {
		log.Fatalf("failed to close database: %v", err)
	}

	log.Println("gracefully shutdown")
}
