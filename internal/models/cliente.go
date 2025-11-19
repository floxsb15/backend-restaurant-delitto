package models

import "time"

type Cliente struct {
    ID          uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Nombre      string    `gorm:"column:nombre;not null" json:"nombre"`
    RazonSocial string    `gorm:"column:razon_social" json:"razon_social"`
    Email       string    `gorm:"column:email" json:"email"`
    Telefono    string    `gorm:"column:telefono" json:"telefono"`
    Nit         string    `gorm:"column:nit" json:"nit"`
    CreatedAt   time.Time `gorm:"default:now()" json:"-"`
    UpdatedAt   time.Time `json:"-"`
}

func (Cliente) TableName() string {
    return "clientes"
}
