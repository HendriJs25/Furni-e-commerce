package bootstrap

import (
	"furni/internal/config"
	"furni/internal/logger"
	"os"

	"github.com/sirupsen/logrus"
)

func SetupLogger(cfg config.App) {
	logger.Log.SetOutput(os.Stdout)

	if cfg.IsDebugMode {
		logger.Log.SetLevel(logrus.DebugLevel)
		logger.Log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
		return
	}

	logger.Log.SetLevel(logrus.InfoLevel)
	logger.Log.SetFormatter(&logrus.JSONFormatter{})
}
