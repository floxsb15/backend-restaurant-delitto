package models

import (
	"database/sql"
	"time"
)

type Producto struct {
    ID          uint    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Nombre      string  `gorm:"column:nombre;not null" json:"nombre"`
    Descripcion string  `gorm:"column:descripcion" json:"descripcion"`
    Precio      float64 `gorm:"not null" json:"precio" format:"%.2f"`
    Imagen      string  `gorm:"column:imagen" json:"imagen"`
    Estado      bool    `gorm:"column:estado" json:"estado"`
    IDCategoria uint    `gorm:"column:id_categoria" json:"id_categoria"`
    IDInsumo    sql.NullInt64 `gorm:"column:id_insumo" json:"id_insumo"`
    ConsumoPorUnidad float64    `gorm:"column:consumo_por_unidad;default:0" json:"consumo_por_unidad"`

	Categoria CategoriaProducto `gorm:"foreignKey:IDCategoria;reference:ID" json:"-"`
	Insumo    Insumo            `gorm:"foreignKey:IDInsumo;reference:ID" json:"-"`

	CreatedAt time.Time `gorm:"default:now()" json:"-"`
	UpdatedAt time.Time `json:"-"`
}

func (Producto) TableName() string {
	return "productos"
}
