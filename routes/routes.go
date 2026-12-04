package routes

import (
	"go-fiber-gorm/controllers"
	"go-fiber-gorm/middleware"
	"go-fiber-gorm/repositories"
	"go-fiber-gorm/services"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func NewRoutes(r *fiber.App, db *gorm.DB) {

	userEntityRepo := repositories.NewUserRepository(db)
	productEntityRepo := repositories.NewProductRepository(db)

	userProfileService := services.NewUserProfileService(userEntityRepo)
	authService := services.NewAuthService(userEntityRepo)
	adminUserService := services.NewAdminUserService(userEntityRepo)
	productService := services.NewProductService(productEntityRepo, userEntityRepo)

	userProfileController := controllers.NewUserProfileController(userProfileService)
	authController := controllers.NewAuthController(authService)
	adminUserController := controllers.NewAdminUserController(adminUserService)
	productController := controllers.NewProductController(productService)

	api := r.Group("/api")

	// Authentication (Public)
	auth := api.Group("/auth")
	auth.Post("/register", authController.Register)
	auth.Post("/login", authController.Login)

	// Semua route yang membutuhkan login
	protected := api.Group("/", middleware.AuthMiddleware())
	protected.Post("/auth/logout", authController.Logout)
	protected.Get("/auth/me", authController.Me)

	// Admin
	admin := protected.Group("/admin", middleware.AdminMiddleware())

	// Admin Users
	adminUsers := admin.Group("/users")
	adminUsers.Get("/", adminUserController.Show)
	adminUsers.Post("/", adminUserController.Create)
	adminUsers.Get("/:id<any>", adminUserController.FindByID)
	adminUsers.Patch("/:id<any>", adminUserController.Edit)
	adminUsers.Delete("/:id<any>", adminUserController.DeleteByID)
	adminUsers.Get("/:userId/products", productController.AdminShowByUser)

	// User Routes (Protected)
	users := protected.Group("/user")
	users.Patch("/profile", userProfileController.UpdateProfile)
	users.Patch("/change-password", userProfileController.ChangePassword)

	// Product Routes (Protected)
	products := protected.Group("/products")
	products.Get("/", productController.Show)
	products.Get("/:id", productController.ShowByID)
	products.Post("/", productController.Create)
	products.Put("/:id", productController.Edit)
	products.Delete("/:id", productController.Delete)
}
