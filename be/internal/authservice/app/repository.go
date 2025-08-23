package app

import (
	appRepository "token-golang/internal/authservice/repository"
)

type repository struct {
	userRepository appRepository.UserRepository
}

func newRepository(
	client *client,
) *repository {
	return &repository{
		userRepository: appRepository.NewUserRepository(client.db),
	}
}
