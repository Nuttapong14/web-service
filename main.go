package main

import (
	"log"

	"github.com/Nuttapong14/web-service/handler"
	"github.com/Nuttapong14/web-service/model"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func setupRoutes(app *fiber.App, db *gorm.DB) {
	// Public routes
	app.Post("/register", func(c *fiber.Ctx) error {
		return handler.RegisterHandler(c, db)
	})
	app.Post("/login", func(c *fiber.Ctx) error {
		return handler.LoginHandler(c, db)
	})

	// Protected routes group
	api := app.Group("/api", handler.AuthMiddleware)

	// Book routes (protected)
	api.Post("/books", func(c *fiber.Ctx) error {
		return handler.CreateBookHandler(c, db)
	})

	api.Get("/books", func(c *fiber.Ctx) error {
		return handler.GetBooksHandler(c, db)
	})

	api.Get("/books/:id", func(c *fiber.Ctx) error {
		return handler.GetBookHandler(c, db)
	})

	api.Put("/books/:id", func(c *fiber.Ctx) error {
		return handler.UpdateBookHandler(c, db)
	})

	api.Delete("/books/:id", func(c *fiber.Ctx) error {
		return handler.DeleteBookHandler(c, db)
	})
}

func main() {
	db := model.InitDB()
	app := fiber.New()

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	setupRoutes(app, db)
	
	// Start server
	log.Fatal(app.Listen(":8080"))
}
