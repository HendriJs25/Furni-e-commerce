package request

import "furni/internal/services/auth"

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func ToLoginInput(req LoginRequest) *auth.LoginInput {
	return &auth.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	}
}
