package routes

import (
	"shop-api/handlers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {

	api := app.Group("/api")

	api.Get("/products", handlers.GetProducts)
	api.Post("/products", handlers.CreateProduct)
}