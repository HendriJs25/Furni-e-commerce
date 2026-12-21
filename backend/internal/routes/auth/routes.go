package auth

import (
	"furni/internal/handler"

	"github.com/gin-gonic/gin"
)

func Register(router *gin.RouterGroup, handlers *handler.Registry) {
	auth := router.Group("/auth")

	auth.POST("/login", handlers.AuthHandler.Login)
}
