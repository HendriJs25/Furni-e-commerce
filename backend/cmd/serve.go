package cmd

import (
	"furni/internal/bootstrap"
	"furni/internal/common/response"
	"furni/internal/constants"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start HTTP server",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runServer()
	},
}

func runServer() error {
	bootstrap.SetupAppMode(cfg.App)
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, response.Response{
			Base: response.BaseResponse{
				StatusCode: http.StatusNotFound,
				Message:    "指定されたパスが見つかりません",
				IsError:    true,
				Code:       constants.CodeNotFound,
			},
		})
	})
}
