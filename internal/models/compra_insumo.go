package models

import "time"

type CompraInsumo struct {
    ID          uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Fecha       time.Time `gorm:"column:fecha;not null" json:"fecha"`
    Total       uint      `gorm:"column:total;not null" json:"total"`
    MetodoPago  string    `gorm:"column:metodo_pago;not null;default:'EFECTIVO'" json:"metodo_pago"`

    IDProveedor uint      `gorm:"column:id_proveedor;not null" json:"id_proveedor"`
    Proveedor   Proveedor `gorm:"foreignKey:IDProveedor;reference:ID" json:"-"`

    CreatedAt time.Time `gorm:"default:now()" json:"-"`
    UpdatedAt time.Time `json:"-"`
}

func (CompraInsumo) TableName() string {
    return "compras_insumos"
}
