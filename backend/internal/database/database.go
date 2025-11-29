package database

import (
	"log"

	"github.com/christophecraig/megacoinche/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB holds the database connection
var DB *gorm.DB

// ConnectDB connects to the PostgreSQL database
func ConnectDB(dsn string) {
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run auto migration for all models
	err = DB.AutoMigrate(
		&models.User{},
		&models.UserStats{},
		&models.GameSession{},
		&models.Game{},
		&models.GamePlayer{},
		&models.Round{},
		&models.Trick{},
		&models.GameChat{},
		&models.GameHistory{},
		&models.GameHistoryPlayer{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	
	log.Println("Database connected and migrated successfully")
}
