package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// creacion de nuestra primera estructura
type Tienda struct {
	gorm.Model        // con este comando se crea automaticamente 4 campos
	Nombre     string `gorm:"unique;not null" json:"nombre"`
	Ciudad     string `gorm:"not null" json:"ciudad"`
	Direccion  string `gorm:"not null" json:"direccion"`
}

var DB *gorm.DB // conexion a la base de datos

func ConexionDB() {
	var err error // almacenamos el error
	DB, err = gorm.Open(sqlite.Open("Sucursal.db"), &gorm.Config{})
	if err != nil {
		panic("Fallo al conectar a la base de datos")
	}
	DB.AutoMigrate(&Tienda{}) // creame una tabla basandose en mi estructura
}
