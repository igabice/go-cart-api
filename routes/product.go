package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/igabice/fiber-api/database"
	"github.com/igabice/fiber-api/models"
)

type Product struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	SerialNumber string `json:"serial_number"`
}

func CreateResponseProduct(product models.Product) Product {
	return Product{ID: product.ID, Name: product.Name, SerialNumber: product.SelrialNumber}
}

func CreateProduct(c *fiber.Ctx) error {
	var product models.Product

	if err := c.BodyParser(&product); err != nil {
		c.Status(400).JSON(err.Error())
	}

	database.Database.Db.Create(&product)

	response := CreateResponseProduct(product)

	return c.Status(201).JSON(response)

}
