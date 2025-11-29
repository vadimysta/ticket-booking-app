package gorm

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewGORMPostgres(dsn string) *gorm.DB {

	newLogger := logger.New(
        log.New(log.Writer(), "\r\n[GORM] ", log.LstdFlags),
        logger.Config{
            SlowThreshold:             time.Second,   
            LogLevel:                  logger.Warn,   
            IgnoreRecordNotFoundError: true,          
            Colorful:                  true,
        },
    )

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB from GORM: %v", err)
	}

	sqlDB.SetMaxOpenConns(50) 
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db

}