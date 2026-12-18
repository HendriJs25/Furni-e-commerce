package health

import (
	healthhandler "furni/internal/handler/health"

	"github.com/gin-gonic/gin"
)

func Register(router *gin.RouterGroup, healthHandler *healthhandler.Handler) {
	router.GET("/health", healthHandler.Health)
}
