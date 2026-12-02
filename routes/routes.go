package routes

import (
	"go-fiber-gorm/controllers"
	"go-fiber-gorm/middleware"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func NewRoutes(r *fiber.App, db *gorm.DB) {
	api := r.Group("/api")

	// Authentication (Public)
	auth := api.Group("/auth")
	auth.Post("/register", controllers.RegisterController(db))
	auth.Post("/login", controllers.LoginController(db))

	// Semua route yang membutuhkan login
	protected := api.Group("/", middleware.AuthMiddleware())

	protected.Post("/auth/logout", controllers.LogoutController)
	protected.Get("/auth/me", controllers.MeController(db))

	// User Management (Khusus Admin)
	adminUsers := protected.Group("/users", middleware.AdminMiddleware())

	adminUsers.Get("/", controllers.UserControllerShow(db))
	adminUsers.Post("/", controllers.UserControllerCreate(db))
	adminUsers.Get("/:id<any>", controllers.UserControllerFindByID(db))
	adminUsers.Patch("/:id<any>", controllers.UserControllerEdit(db))
	adminUsers.Delete("/:id<any>", controllers.UserControllerDeleteByID(db))
}
