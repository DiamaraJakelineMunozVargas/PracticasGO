package webserver

import (
	"DiamaraJakelineMunozVargas/TiendaSucursalGO/database"

	"github.com/gofiber/fiber/v2"
)

func CrearTienda(c *fiber.Ctx) error {
	type StructDatos struct {
		Nombre string `json:"nombre"`
		Ciudad string `json:"ciudad"`
	}
	var tiendas StructDatos                        //preparando el contenedor
	if err := c.BodyParser(&tiendas); err != nil { // bodyparser para el cuerpo del post
		return c.Status(400).SendString("Error al parsear el body")
	}
	var existe database.Tienda // llama a la estructura
	result := database.DB.Where("nombre = ?", tiendas.Nombre).First(&existe)
	if result.Error == nil {
		return c.Status(400).SendString("Error: este nombre ya existe")
	}
	nuevatienda := (tiendas.Nombre)
	if err := database.DB.Create(&nuevatienda).Error; err != nil {
		return c.Status(500).SendString("Error al guardar tienda")
	}
	return c.JSON(fiber.Map{
		"status": "ok",
		"Tienda": nuevatienda,
	})
}
