package main

import (
	"DiamaraJakelineMunozVargas/TiendaSucursalGO/database"
	"DiamaraJakelineMunozVargas/TiendaSucursalGO/webserver"
)

func main() {
	database.ConexionDB()
	webserver.Inicio()
}
