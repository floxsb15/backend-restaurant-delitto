package models

type ProductoInsumo struct {
    ID          uint    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    IDProducto  uint    `gorm:"column:id_producto;not null" json:"id_producto"`
    IDInsumo    uint    `gorm:"column:id_insumo;not null" json:"id_insumo"`
    CantidadUsada float64 `gorm:"column:cantidad_usada;not null;default:0" json:"cantidad_usada"`
}

func (ProductoInsumo) TableName() string {
    return "producto_insumo"
}

