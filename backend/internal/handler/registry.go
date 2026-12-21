package handler

import (
	authhandler "furni/internal/handler/auth"
	healthhandler "furni/internal/handler/health"
	"furni/internal/services"

	customValidator "github.com/go-playground/validator/v10"
)

type Registry struct {
	HealthHandler *healthhandler.Handler
	AuthHandler   *authhandler.Handler
}

func NewRegistry(services *services.Registry, validate *customValidator.Validate) *Registry {
	return &Registry{
		HealthHandler: healthhandler.NewHandler(),
		AuthHandler:   authhandler.NewHandler(services.AuthService, validate),
	}
}
