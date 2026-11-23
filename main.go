package main

import (
	"go-fiber-gorm/routes"
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()

	routes.NewRoutes(app)

	log.Fatal(app.Listen(":8080"))
}
