package db

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	dsn := os.Getenv("DATABASE_URL")

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}

	// migrate public schema models
	if err := db.AutoMigrate(
		&public.Admin{},
		&public.ActionLog{},
		&public.Organization{},
	); err != nil {
		log.Fatalf("failed to migrate public models: %v", err)
	}

	log.Println("✅ Database connected")
	return db
}

func ConnectPostgres(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}

	if err := db.AutoMigrate(
		&public.Admin{},
		&public.ActionLog{},
		&public.Organization{},
	); err != nil {
		log.Fatalf("failed to migrate public models: %v", err)
	}

	return db
}
