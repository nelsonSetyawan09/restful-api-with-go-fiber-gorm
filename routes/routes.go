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

	// Admin
	admin := protected.Group("/admin", middleware.AdminMiddleware())

	// Admin Users
	adminUsers := admin.Group("/users")
	adminUsers.Get("/", controllers.UserControllerShow(db))
	adminUsers.Post("/", controllers.UserControllerCreate(db))
	adminUsers.Get("/:id<any>", controllers.UserControllerFindByID(db))
	adminUsers.Patch("/:id<any>", controllers.UserControllerEdit(db))
	adminUsers.Delete("/:id<any>", controllers.UserControllerDeleteByID(db))
	adminUsers.Get("/:userId/products", controllers.ProductControllerAdminShowByUser(db))

	// User Routes (Protected)
	users := protected.Group("/user")
	users.Patch("/profile", controllers.UserProfileControllerUpdate(db))
	users.Patch("/change-password", controllers.UserChangePasswordController(db))

	// Product Routes (Protected)
	products := protected.Group("/products")
	products.Get("/", controllers.ProductControllerShow(db))
	products.Get("/:id", controllers.ProductControllerShowByID(db))
	products.Post("/", controllers.ProductControllerCreate(db))
	products.Put("/:id", controllers.ProductControllerEdit(db))
	products.Delete("/:id", controllers.ProductControllerDelete(db))
}
