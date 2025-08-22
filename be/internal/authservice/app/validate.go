package app

import (
	appValidate "token-golang/internal/authservice/validate"

	"github.com/go-playground/validator/v10"
)

type validate struct {
	authValidate appValidate.AuthValidate
}

func newValidate(
	validator *validator.Validate,
) *validate {
	return &validate{
		authValidate: appValidate.NewAuthValidate(validator),
	}
}
