package main

import (
	"go-fiber-gorm/database"
	"go-fiber-gorm/database/migration"
	"go-fiber-gorm/middleware"
	"go-fiber-gorm/routes"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	// Jalankan cleanup refresh token
	// services.CleanupExpiredRefreshTokens(db)

	if err := migration.RunMigration(db); err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected successfully:", db.Name())

	app := fiber.New()

	app.Use(middleware.IPRateLimitMiddleware(), middleware.CORSMiddleware())

	routes.NewRoutes(app, db)

	log.Fatal(app.Listen(":8080"))
}
