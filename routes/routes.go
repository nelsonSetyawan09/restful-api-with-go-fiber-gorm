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
	refreshTokenRepo := repositories.NewRefreshTokenRepository(db)

	userProfileService := services.NewUserProfileService(userEntityRepo)
	authService := services.NewAuthService(userEntityRepo, refreshTokenRepo)
	adminUserService := services.NewAdminUserService(userEntityRepo)
	productService := services.NewProductService(productEntityRepo, userEntityRepo)
	profileService := services.NewProfileService(userEntityRepo)

	userProfileController := controllers.NewUserProfileController(userProfileService)
	authController := controllers.NewAuthController(authService)
	adminUserController := controllers.NewAdminUserController(adminUserService)
	productController := controllers.NewProductController(productService)
	profileController := controllers.NewProfileController(profileService)

	api := r.Group("/api")

	// Authentication (Public)
	auth := api.Group("/auth")
	auth.Post("/register", authController.Register) // admin and user can register (role will be set to "user" by default)
	auth.Post("/login", authController.Login)
	auth.Post("/refresh", authController.RefreshToken)

	// Semua route yang membutuhkan login
	protected := api.Group("/", middleware.AuthMiddleware(db), middleware.UserRateLimitMiddleware())
	protected.Post("/auth/logout", authController.Logout)
	protected.Get("/auth/me", authController.Me)

	// Admin
	admin := protected.Group("/admin", middleware.AdminMiddleware())

	admin.Get("/users", adminUserController.GetAllUsers)       // admin can view all user
	admin.Get("/admins", adminUserController.GetAllAdmins)     // admin can view all admins
	admin.Get("/users/:id<any>", adminUserController.FindByID) // admin can view user details
	admin.Patch("/profile", profileController.Update)
	admin.Patch("/users/:id<any>", profileController.UpdateByID)    // admin can edit user or admin by ID
	admin.Delete("/users/:id<any>", adminUserController.DeleteByID) // admin can delete user or admin by ID
	admin.Get("/products", productController.AdminShowAll)
	admin.Patch("/products/:id/status", productController.AdminUpdateStatus)

	// User Routes (Protected)
	users := protected.Group("/user")
	users.Patch("/profile", profileController.Update)
	users.Patch("/change-password", userProfileController.ChangePassword)

	// Product Routes (Protected)
	products := protected.Group("/products")
	products.Get("/", productController.Show)
	products.Get("/:id", productController.ShowByID)
	products.Post("/", productController.Create)
	products.Patch("/:id", productController.Edit)
	products.Delete("/:id", productController.Delete)

}
