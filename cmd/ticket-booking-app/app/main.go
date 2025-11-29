package main

import (
	"log"
	"os"

	"github.com/vadimysta/ticket-booking-app/internal/app"
	"github.com/vadimysta/ticket-booking-app/internal/config"
	"github.com/vadimysta/ticket-booking-app/internal/lib/logger/sl"
	"github.com/vadimysta/ticket-booking-app/internal/logger"
	"github.com/vadimysta/ticket-booking-app/internal/repository"
	"github.com/vadimysta/ticket-booking-app/internal/storage/gorm"
)

func main() {

	cfg, err := config.ConfigMustLoad()
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	log.Println("Configs initialized successfully", sl.Env(cfg.Env))

	logger := logger.SetupLogger(cfg)

	logger.Info("The logger has been successfully initialized")

	data := gorm.NewGORMPostgres(cfg.PostgresPath)

	logger.Info("he database has been initialized successfully")

	repos := repository.NewRepositories(data)

	app := app.New(cfg, logger, repos)
	
	logger.Info("Application initialized")

	if err := app.Server(); err != nil {
		logger.Error("Error starts server", sl.Err(err))
	}

	logger.Info("Server started successfully")

}