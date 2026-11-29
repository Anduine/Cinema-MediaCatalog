package main

import (
	"catalog-service/internal/app"
	"catalog-service/internal/config"
	"catalog-service/pkg/logger"
)

func main() {
	config := config.MustLoadConfig()

	logger.SetupGlobalLogger(config.Logger.Env, config.Logger.LogLevel, config.Logger.LogTimeZone)

	app.Run(config)
}
