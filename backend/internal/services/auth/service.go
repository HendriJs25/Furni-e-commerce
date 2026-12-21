package auth

import (
	"context"
	"errors"
	"furni/internal/common/helper"
	errConstant "furni/internal/constants/error"
	userrepository "furni/internal/repository/user"
)

type service struct {
	userRepository userrepository.Repository
}

type Service interface {
	Login(ctx context.Context, input *LoginInput) (*LoginResult, error)
}

func NewService(userRepository userrepository.Repository) Service {
	return &service{
		userRepository: userRepository,
	}
}

func (s *service) Login(ctx context.Context, input *LoginInput) (*LoginResult, error) {
	normalizedEmail := helper.NormalizeEmail(input.Email)
	user, err := s.userRepository.FindByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, errConstant.ErrUserNotFound) {
			return nil, errConstant.ErrInvalidCredentials
		}
	}

	isVerify := helper.VerifyPassword(input.Password, user.PasswordHash)
	if !isVerify {
		return nil, errConstant.ErrInvalidCredentials
	}

	csrfToken, err := helper.GenerateCSRFToken()
	if err != nil {
		return nil, err
	}

	result := ToLoginResult(csrfToken)
	return result, nil
}
