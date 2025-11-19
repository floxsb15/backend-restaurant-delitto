package models

import "time"

// CupoDiario define el cupo diario por producto del menú (sin inventario vinculado)
type CupoDiario struct {
    ID         uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Fecha      time.Time `gorm:"column:fecha;type:date;index:idx_cupo_producto_fecha,unique" json:"fecha"`
    IDProducto uint      `gorm:"column:id_producto;not null;index:idx_cupo_producto_fecha,unique" json:"id_producto"`
    Cupo       uint      `gorm:"column:cupo;not null" json:"cupo"`
    Estado     string    `gorm:"column:estado;not null;default:'abierto'" json:"estado"` // "abierto" | "cerrado"

    CreatedAt time.Time `gorm:"default:now()" json:"-"`
    UpdatedAt time.Time `json:"-"`
}

func (CupoDiario) TableName() string { return "cupos_diarios" }

