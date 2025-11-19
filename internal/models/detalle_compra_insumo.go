package models

type DetalleCompraInsumo struct {
    ID            uint    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    IDCompra      uint    `gorm:"column:id_compra;not null" json:"id_compra"`
    IDInsumo      uint    `gorm:"column:id_insumo;not null" json:"id_insumo"`
    Cantidad      float64 `gorm:"column:cantidad;not null" json:"cantidad"`
    PrecioUnitario uint   `gorm:"column:precio_unitario;not null" json:"precio_unitario"`
}

func (DetalleCompraInsumo) TableName() string {
    return "detalle_compras_insumos"
}

