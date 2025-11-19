package models

import (
	"time"
)

type Pedido struct {
    ID            uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Fecha         time.Time `gorm:"column:fecha;not null" json:"fecha"`
    Estado        string    `gorm:"column:estado;size:100;not null" json:"estado"`
    Origen        string    `gorm:"column:origen" json:"origen"`
    Comentario    string    `gorm:"column:comentario" json:"comentario"`
    IDMesa        *uint     `gorm:"column:id_mesa" json:"id_mesa,omitempty"`
    IDCliente     *uint     `gorm:"column:id_cliente" json:"id_cliente,omitempty"`
    MontoRecibido float64   `gorm:"column:monto_recibido" json:"monto_recibido"`
    MetodoPago    string    `gorm:"column:metodo_pago" json:"metodo_pago"`
    Cambio        float64   `gorm:"column:cambio" json:"cambio"`
	// IDUsuario uint      `gorm:"column:id_usuario" json:"id_usuario,omitempty"`

    Mesa    Mesa    `gorm:"foreignkey:IDMesa;reference:ID" json:"-"`
    Cliente Cliente `gorm:"foreignKey:IDCliente;references:ID;constraint:OnDelete:SET NULL" json:"-"`
	// Usuario Usuario `gorm:"foreignKey:IDUsuario;reference:ID" json:"-"`

	CreatedAt time.Time `gorm:"default:now()" json:"-"`
	UpdatedAt time.Time `json:"-"`
}

func (Pedido) TableName() string {
	return "pedidos"
}
