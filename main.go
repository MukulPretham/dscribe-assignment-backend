package main

import (
	"errors"
	"log"
	"os"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Could not load .env. Check its format and permissions.")
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required. Set it in .env.")
	}

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("get PostgreSQL connection pool: %v", err)
	}
	defer sqlDB.Close()

	if err := db.AutoMigrate(&Patient{}); err != nil {
		log.Fatalf("migrate patients table: %v", err)
	}

	admissionLocation, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		log.Fatalf("load admission timezone: %v", err)
	}

	frontendOrigin := strings.TrimSpace(os.Getenv("FRONTEND_ORIGIN"))
	if frontendOrigin == "" {
		frontendOrigin = "http://localhost:5173"
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	router := newRouter(db, frontendOrigin, admissionLocation)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("start Gin server: %v", err)
	}
}
