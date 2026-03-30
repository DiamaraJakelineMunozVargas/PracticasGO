package webserver

import "github.com/gofiber/fiber/v2"

func Inicio() {
	app := fiber.New()
	//para llamar al router
	api := app.Group("/api")
	Router(api)
	app.Listen(":8080")
}
