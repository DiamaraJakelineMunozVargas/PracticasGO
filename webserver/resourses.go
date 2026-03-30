package webserver

import (
	"DiamaraJakelineMunozVargas/TiendaSucursalGO/database"

	"github.com/gofiber/fiber/v2"
)

// metodo post
func CrearTienda(c *fiber.Ctx) error {
	type StructDatos struct {
		Nombre    string `json:"nombre"`
		Ciudad    string `json:"ciudad"`
		Direccion string `json:"direccion"`
	}
	var ren StructDatos                        //preparando el contenedor
	if err := c.BodyParser(&ren); err != nil { // bodyparser para el cuerpo del post
		return c.Status(400).SendString("Error al parsear el body")
	}
	// para que no exista nombres repetidos
	var existe database.Tienda // llama a la estructura
	result := database.DB.Where("nombre = ?", ren.Nombre).First(&existe)
	if result.Error == nil {
		return c.Status(400).SendString("Error: este nombre ya existe")
	}
	// nuevatienda := (ren.Nombre)
	nuevatienda := database.Tienda{
		Nombre:    ren.Nombre,
		Ciudad:    ren.Ciudad,
		Direccion: ren.Direccion,
	}

	if err := database.DB.Create(&nuevatienda).Error; err != nil {
		return c.Status(500).SendString("Error al guardar tienda" + err.Error())
	}
	return c.JSON(fiber.Map{
		"status": "ok",
		"Tienda": nuevatienda,
	})
}

// metodo get
func MostrarTienda(c *fiber.Ctx) error {
	var todos []database.Tienda // llama a la estructura de la base de datos
	database.DB.Find(&todos)
	return c.JSON(todos)
}

// filtro para buscar por ciudad
func BuscarxCiudad(c *fiber.Ctx) error {
	ciudad := c.Params("ciudad") // recibe la ciudad desde la url
	var city []database.Tienda   // llama a la estructura
	/*para que cuando el usuario coloque en el buscador
	"Santa" lo busque y devuelva todo los resultados que se parezcan dentro
	de la columna CIUDAD*/
	database.DB.Where("ciudad LIKE ?", "%"+ciudad+"%").Find(&city)
	return c.JSON(city)
}

// metodo update
func ActualizarDireccion(c *fiber.Ctx) error {
	nombre := c.Params("nombre") //recibe un parametro desde la url
	type BodyNuevaDireccion struct {
		Direccion string `json:"direccion"`
	}
	var nuevadireccion BodyNuevaDireccion
	c.BodyParser(&nuevadireccion)
	database.DB.Model(database.Tienda{}).Where("nombre = ?", nombre).Update("direccion", nuevadireccion.Direccion)
	return c.SendString("Nueva direccion para la tienda: " + nombre + "direccion actualizada: " + nuevadireccion.Direccion)
}
