package request

import "token-golang/internal/authservice/entity"

type LoginRequest struct {
	Username string `json:"username" validate:"required,min=3,max=20"`
	Password string `json:"password" validate:"required,min=8,max=20"`
}

type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=20"`
	Password string `json:"password" validate:"required,min=8,max=20"`
}

func (r *RegisterRequest) ToEntity() entity.User {
	return entity.User{
		Username: r.Username,
		Password: r.Password,
	}
}
