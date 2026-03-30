package webserver

import (
	"github.com/gofiber/fiber/v2"
)

func Router(router fiber.Router) {
	router.Post("/creartienda", CrearTienda)
	router.Get("/mostrartiendas", MostrarTienda)
	router.Get("/tiendas/:ciudad", BuscarxCiudad)
	router.Put("/tienda/:nombre", ActualizarDireccion)
}
