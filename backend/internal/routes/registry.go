package routes

import (
	"furni/internal/handler"
	"furni/internal/routes/auth"
	"furni/internal/routes/health"

	"github.com/gin-gonic/gin"
)

type Registry struct {
	router   *gin.RouterGroup
	handlers *handler.Registry
}

func NewRegistry(router *gin.RouterGroup, handlers *handler.Registry) *Registry {
	return &Registry{
		router:   router,
		handlers: handlers,
	}
}

func (r *Registry) RegisterRoutes() {
	health.Register(r.router, r.handlers.HealthHandler)
	auth.Register(r.router, r.handlers)
}
