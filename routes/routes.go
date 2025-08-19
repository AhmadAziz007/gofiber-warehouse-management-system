package routes

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"warehouse-management-system/controller"
	"warehouse-management-system/middlewares"
	"warehouse-management-system/service"
)

func Setup(app *fiber.App, db *gorm.DB) {
	dashboardService := service.NewDashboardService(db)
	dashboardController := controller.NewDashboardController(dashboardService)

	userService := service.NewUserService(db)
	userController := controller.NewUserController(userService)

	roleService := service.NewRoleService(db)
	roleController := controller.NewRoleController(roleService)

	productService := service.NewProductService(db)
	productController := controller.NewProductController(productService)

	app.Post("/api/register", controller.Register)
	app.Post("/api/login", controller.Login)

	app.Use(middlewares.IsAuthenticated)

	app.Put("/api/users/info", controller.UpdateInfo)
	app.Put("/api/users/password", controller.UpdatePassword)

	app.Get("/api/user", controller.User)
	app.Post("/api/logout", controller.Logout)

	app.Get("/api/", dashboardController.GetDashboard)

	//users
	app.Get("/api/users", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "users"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return userController.AllUsers(c)
	})

	app.Post("/api/users", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "users"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return userController.CreateUser(c)
	})

	app.Get("/api/users/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "users"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return userController.GetUser(c)
	})

	app.Put("/api/users/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "users"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return userController.UpdateUser(c)
	})

	app.Delete("/api/users/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "users"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return userController.DeleteUser(c)
	})

	//roles
	app.Get("/api/roles", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "roles"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return roleController.AllRoles(c)
	})

	app.Post("/api/roles", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "roles"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return roleController.CreateRole(c)
	})

	app.Get("/api/roles/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "roles"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return roleController.GetRole(c)
	})

	app.Put("/api/roles/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "roles"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return roleController.UpdateRole(c)
	})

	app.Delete("/api/roles/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "roles"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return roleController.DeleteRole(c)
	})

	// Products
	app.Post("/api/products", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "products"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return productController.CreateProduct(c)
	})

	app.Put("/api/products/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "products"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return productController.UpdateProduct(c)
	})

	app.Delete("/api/products/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "products"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return productController.DeleteProduct(c)
	})

	app.Get("/api/products/:id", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "products"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return productController.GetProduct(c)
	})

	app.Post("/api/products/search", func(c *fiber.Ctx) error {
		if err := middlewares.IsAuthorized(c, "products"); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		return productController.AllProduct(c)
	})

	app.Get("/api/permissions", controller.AllPermissions)

}