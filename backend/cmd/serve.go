package cmd

import (
	"context"
	"errors"
	"fmt"
	"furni/internal/bootstrap"
	"furni/internal/common/response"
	"furni/internal/common/validator"
	"furni/internal/constants"
	"furni/internal/database"
	"furni/internal/handler"
	"furni/internal/logger"
	"furni/internal/middleware"
	"furni/internal/repository"
	"furni/internal/routes"
	"furni/internal/services"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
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
	postgres, err := database.NewPostgres(cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres: %w", err)
	}

	defer func() {
		if err := postgres.Close(); err != nil {
			logger.Log.WithError(err).Error("failed to close postgres connection")
		}
	}()

	logger.Log.WithFields(logrus.Fields{
		"host": cfg.Database.Host,
		"port": cfg.Database.Port,
		"name": cfg.Database.Name,
	}).Info("postgres connection established")

	v, err := validator.New()
	if err != nil {
		return fmt.Errorf("failed to initialize validator: %w", err)
	}

	repositoryRegistry := repository.NewRegistry(postgres.DB)
	serviceRegistry := services.NewRegistry(repositoryRegistry)
	handlerRegistry := handler.NewRegistry(serviceRegistry, v)

	bootstrap.SetupAppMode(cfg.App)
	router := gin.New()
	router.Use(middleware.RequestID(), middleware.RequestLogger(), middleware.HandlePanic())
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

	router.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, response.Response{
			Base: response.BaseResponse{
				StatusCode: http.StatusMethodNotAllowed,
				Message:    "指定されたHTTPメソッドは許可されていません",
				IsError:    true,
				Code:       constants.CodeNoMethodFound,
			},
		})
	})

	group := router.Group("api/v1")
	routerRegistry := routes.NewRegistry(group, handlerRegistry)
	routerRegistry.RegisterRoutes()

	srv := &http.Server{
		Addr:    cfg.ServerAddress(),
		Handler: router,
	}

	serverErr := make(chan error, 1)

	signalCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Log.WithFields(logrus.Fields{
			"environment": cfg.App.Env,
			"address":     cfg.ServerAddress(),
		}).Info("starting api server")

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case <-signalCtx.Done():
		logger.Log.Info("shutdown signal received")
	case err := <-serverErr:
		return fmt.Errorf("user service stopped unexpectedly: %w", err)
	}

	stop()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.WithError(err).Warn("failed to gracefully shutdown api server")
		_ = srv.Close()
		return fmt.Errorf("forced to shutdown: %w", err)
	}
	logger.Log.Info("service exited gracefully")
	return nil
}
