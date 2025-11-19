package controllers

import (
    "backend-restaurant-delitto/internal/db"
    "backend-restaurant-delitto/internal/models"
    "backend-restaurant-delitto/internal/querys"
    "encoding/json"
    "net/http"
    "time"
    "fmt"

    "github.com/gorilla/mux"
)

type ItemCompra struct {
    IDInsumo      uint    `json:"id_insumo"`
    Cantidad      float64 `json:"cantidad"`
    PrecioUnitario uint   `json:"precio_unitario"`
}

type NuevaCompra struct {
    IDProveedor uint        `json:"id_proveedor"`
    Fecha       *time.Time  `json:"fecha"`
    Items       []ItemCompra `json:"items"`
    MetodoPago  string      `json:"metodo_pago"`
}

type CompraListado struct {
    ID              uint      `json:"id"`
    Fecha           time.Time `json:"fecha"`
    Total           uint      `json:"total"`
    MetodoPago      string    `json:"metodo_pago"`
    IDProveedor     uint      `json:"id_proveedor"`
    NombreProveedor string    `json:"nombre_proveedor"`
    Items           int64     `json:"items"`
    Productos       string    `json:"productos"`
}

func ObtenerComprasInsumos(w http.ResponseWriter, r *http.Request) {
    var compras []CompraListado
    err := db.GDB.Raw(querys.ComprasInsumos).Scan(&compras).Error
    if err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(compras)
}

func RegistrarCompraInsumos(w http.ResponseWriter, r *http.Request) {
    var payload NuevaCompra
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    if len(payload.Items) == 0 {
        http.Error(w, "La compra debe tener al menos un item", http.StatusBadRequest)
        return
    }

    fecha := time.Now()
    if payload.Fecha != nil {
        fecha = *payload.Fecha
    }

    var total uint = 0
    for _, it := range payload.Items {
        // calcular subtotal conservando decimales en cantidad
        subtotal := uint(it.Cantidad * float64(it.PrecioUnitario))
        total += subtotal
    }

    // Normalizar método de pago
    metodo := "EFECTIVO"
    if payload.MetodoPago == "QR" { metodo = "QR" }

    tx := db.GDB.Begin()
    compra := models.CompraInsumo{
        Fecha:       fecha,
        Total:       total,
        IDProveedor: payload.IDProveedor,
        MetodoPago:  metodo,
    }
    if err := tx.Create(&compra).Error; err != nil {
        tx.Rollback()
        http.Error(w, "Error al crear la compra", http.StatusInternalServerError)
        return
    }

    for _, it := range payload.Items {
        det := models.DetalleCompraInsumo{
            IDCompra:      compra.ID,
            IDInsumo:      it.IDInsumo,
            Cantidad:      it.Cantidad,
            PrecioUnitario: it.PrecioUnitario,
        }
        if err := tx.Create(&det).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Error al crear el detalle de compra", http.StatusInternalServerError)
            return
        }
        // Actualizar stock solo si es producto comercial (tipo_compra = 'PRODUCTOS')
        var ins models.Insumo
        if err := tx.Where("id = ?", it.IDInsumo).First(&ins).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Insumo no encontrado", http.StatusBadRequest)
            return
        }
        if ins.TipoCompra == "PRODUCTOS" {
            ins.StockActual = ins.StockActual + it.Cantidad
            if err := tx.Save(&ins).Error; err != nil {
                tx.Rollback()
                http.Error(w, "Error al actualizar stock del producto comercial", http.StatusInternalServerError)
                return
            }
        }
    }

    if err := tx.Commit().Error; err != nil {
        http.Error(w, "Error al confirmar la compra", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(compra)
}

type DetalleCompraItem struct {
    IDInsumo       uint    `json:"id_insumo"`
    Cantidad       float64 `json:"cantidad"`
    PrecioUnitario uint    `json:"precio_unitario"`
    IDCategoria    uint    `json:"id_categoria"`
    TipoCompra     string  `json:"tipo_compra"`
}

type CompraConDetalles struct {
    ID          uint                `json:"id"`
    Fecha       time.Time           `json:"fecha"`
    Total       uint                `json:"total"`
    MetodoPago  string              `json:"metodo_pago"`
    IDProveedor uint                `json:"id_proveedor"`
    Items       []DetalleCompraItem `json:"items"`
}

func ObtenerCompraInsumos(w http.ResponseWriter, r *http.Request) {
    idStr := mux.Vars(r)["id"]
    var id uint
    if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
        http.Error(w, "ID de compra inválido", http.StatusBadRequest)
        return
    }

    var compra models.CompraInsumo
    if err := db.GDB.Where("id = ?", id).First(&compra).Error; err != nil {
        http.Error(w, "Compra no encontrada", http.StatusNotFound)
        return
    }

    // obtener detalles con categoria via join para prellenar correctamente
    type detRow struct {
        IDInsumo       uint
        Cantidad       float64
        PrecioUnitario uint
        IDCategoria    uint
        TipoCompra     string
    }
    var rows []detRow
    if err := db.GDB.Raw(`
        select d.id_insumo, d.cantidad, d.precio_unitario, ins.id_categoria, ins.tipo_compra
        from detalle_compras_insumos d
        join insumos ins on ins.id = d.id_insumo
        where d.id_compra = ?
    `, compra.ID).Scan(&rows).Error; err != nil {
        http.Error(w, "Error al recuperar detalles", http.StatusInternalServerError)
        return
    }

    resp := CompraConDetalles{
        ID:          compra.ID,
        Fecha:       compra.Fecha,
        Total:       compra.Total,
        MetodoPago:  compra.MetodoPago,
        IDProveedor: compra.IDProveedor,
        Items:       make([]DetalleCompraItem, 0, len(rows)),
    }
    for _, d := range rows {
        resp.Items = append(resp.Items, DetalleCompraItem{
            IDInsumo:       d.IDInsumo,
            Cantidad:       d.Cantidad,
            PrecioUnitario: d.PrecioUnitario,
            IDCategoria:    d.IDCategoria,
            TipoCompra:     d.TipoCompra,
        })
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func ModificarCompraInsumos(w http.ResponseWriter, r *http.Request) {
    idStr := mux.Vars(r)["id"]
    var id uint
    if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
        http.Error(w, "ID de compra inválido", http.StatusBadRequest)
        return
    }

    var payload NuevaCompra
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    if len(payload.Items) == 0 {
        http.Error(w, "La compra debe tener al menos un item", http.StatusBadRequest)
        return
    }

    var compra models.CompraInsumo
    if err := db.GDB.Where("id = ?", id).First(&compra).Error; err != nil {
        http.Error(w, "Compra no encontrada", http.StatusNotFound)
        return
    }

    // calcular nuevo total
    var total uint = 0
    for _, it := range payload.Items {
        subtotal := uint(it.Cantidad * float64(it.PrecioUnitario))
        total += subtotal
    }

    // Normalizar método de pago
    metodo := compra.MetodoPago
    if payload.MetodoPago == "QR" { metodo = "QR" } else if payload.MetodoPago == "EFECTIVO" { metodo = "EFECTIVO" }

    tx := db.GDB.Begin()

    // revertir stock de los detalles actuales (solo productos comerciales)
    var detallesActuales []models.DetalleCompraInsumo
    if err := tx.Where("id_compra = ?", compra.ID).Find(&detallesActuales).Error; err != nil {
        tx.Rollback()
        http.Error(w, "Error al obtener detalles actuales", http.StatusInternalServerError)
        return
    }
    for _, d := range detallesActuales {
        var ins models.Insumo
        if err := tx.Where("id = ?", d.IDInsumo).First(&ins).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Insumo no encontrado al revertir stock", http.StatusInternalServerError)
            return
        }
        if ins.TipoCompra == "PRODUCTOS" {
            ins.StockActual = ins.StockActual - d.Cantidad
            if err := tx.Save(&ins).Error; err != nil {
                tx.Rollback()
                http.Error(w, "Error al revertir stock", http.StatusInternalServerError)
                return
            }
        }
    }

    // borrar detalles actuales
    if err := tx.Where("id_compra = ?", compra.ID).Delete(&models.DetalleCompraInsumo{}).Error; err != nil {
        tx.Rollback()
        http.Error(w, "Error al eliminar detalles", http.StatusInternalServerError)
        return
    }

    // crear nuevos detalles y aplicar nuevo stock (solo productos comerciales)
    for _, it := range payload.Items {
        det := models.DetalleCompraInsumo{
            IDCompra:      compra.ID,
            IDInsumo:      it.IDInsumo,
            Cantidad:      it.Cantidad,
            PrecioUnitario: it.PrecioUnitario,
        }
        if err := tx.Create(&det).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Error al crear nuevo detalle", http.StatusInternalServerError)
            return
        }
        var ins models.Insumo
        if err := tx.Where("id = ?", it.IDInsumo).First(&ins).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Insumo no encontrado al aplicar stock", http.StatusInternalServerError)
            return
        }
        if ins.TipoCompra == "PRODUCTOS" {
            ins.StockActual = ins.StockActual + it.Cantidad
            if err := tx.Save(&ins).Error; err != nil {
                tx.Rollback()
                http.Error(w, "Error al actualizar stock", http.StatusInternalServerError)
                return
            }
        }
    }

    // actualizar cabecera
    compra.Total = total
    compra.IDProveedor = payload.IDProveedor
    compra.MetodoPago = metodo
    if payload.Fecha != nil {
        compra.Fecha = *payload.Fecha
    }
    if err := tx.Save(&compra).Error; err != nil {
        tx.Rollback()
        http.Error(w, "Error al actualizar compra", http.StatusInternalServerError)
        return
    }

    if err := tx.Commit().Error; err != nil {
        http.Error(w, "Error al confirmar cambios", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(compra)
}
