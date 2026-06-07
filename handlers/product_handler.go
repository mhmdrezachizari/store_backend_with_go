package handlers

import (
	"shop-api/database"
	"shop-api/models"

	"github.com/gofiber/fiber/v2"
)

func GetProducts(c *fiber.Ctx) error {

	var products []models.Product

	database.DB.Find(&products)

	return c.Status(200).JSON(products)
}

func CreateProduct(c *fiber.Ctx) error {

	var product models.Product

	if err := c.BodyParser(&product); err != nil {

		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	database.DB.Create(&product)

	return c.Status(201).JSON(product)
}