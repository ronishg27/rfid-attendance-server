package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/ronishg27/rfid_attendance/internal/db"
)

// var DB *gorm.DB

func LoadDatabase() *db.Queries {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := os.Getenv("DATABASE_URL")
	gormDB := db.ConnectPostgres(dsn)
	// DB = gormDB
	return db.NewQueries(gormDB)
}
