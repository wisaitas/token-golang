package app

import (
	appHandler "token-golang/internal/authservice/handler"
)

type handler struct {
	authHandler appHandler.AuthHandler
}

func newHandler(
	service *service,
) *handler {
	return &handler{
		authHandler: appHandler.NewAuthHandler(service.authService),
	}
}
