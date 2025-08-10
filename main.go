package main

import (
	"log"
	"github.com/gofiber/fiber/v2"
	"github.com/igabice/fiber-api/database"
	"github.com/igabice/fiber-api/routes"
)

func welcome(c *fiber.Ctx) error {
	return c.JSON("Hello, World!")
}

func setupRoutes(app *fiber.App) {
	app.Get("/api", welcome)

	app.Post("/api/users", routes.CreateUser)
	app.Get("/api/users", routes.GetUsers)
	app.Get("/api/users/:id", routes.GetUser)
	app.Patch("/api/users/:id", routes.UpdateUser)
	app.Delete("/api/users/:id", routes.DeleteUser)

	app.Post("/api/product", routes.CreateProduct)
}

func main() {
	database.ConnectDb()
	app := fiber.New()

	setupRoutes(app)

	log.Fatal(app.Listen(":8000"))

}
