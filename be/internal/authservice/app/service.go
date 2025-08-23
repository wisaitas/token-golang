package app

import (
	appService "token-golang/internal/authservice/service"
)

type service struct {
	authService appService.AuthService
}

func newService(
	repository *repository,
) *service {
	return &service{
		authService: appService.NewAuthService(repository.userRepository),
	}
}
