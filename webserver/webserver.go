package webserver

import "github.com/gofiber/fiber/v2"

func Inicio() {
	app := fiber.New()
	app.Listen(":8080")
}
