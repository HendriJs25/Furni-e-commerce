package services

import (
	"furni/internal/repository"
	authservice "furni/internal/services/auth"
)

type Registry struct {
	AuthService authservice.Service
}

func NewRegistry(repositories *repository.Registry) *Registry {
	return &Registry{
		AuthService: authservice.NewService(repositories.UserRepository),
	}
}
