package controllers

import (
    "backend-restaurant-delitto/internal/db"
    "backend-restaurant-delitto/internal/models"
    "encoding/json"
    "fmt"
    "net/http"

    "github.com/gorilla/mux"
)

// ObtenerInsumosDeProducto retorna todos los insumos con la marca de selección
// y la cantidad usada para el producto indicado.
func ObtenerInsumosDeProducto(w http.ResponseWriter, r *http.Request) {
    idStr := mux.Vars(r)["id"]
    var id uint
    if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
        http.Error(w, "ID de producto inválido", http.StatusBadRequest)
        return
    }

    // Traer todos los insumos y left join con producto_insumo para el producto
    type row struct {
        ID            uint    `json:"id"`
        Nombre        string  `json:"nombre"`
        UnidadMedida  string  `json:"unidad_medida"`
        CantidadUsada float64 `json:"cantidad_usada"`
        Selected      bool    `json:"selected"`
    }

    // Solo insumos de tipo compra INSUMOS (insumos de producción)
    var result []row
    if err := db.GDB.Raw(`
        SELECT i.id, i.nombre, i.unidad_medida,
               COALESCE(pi.cantidad_usada, 0) AS cantidad_usada,
               CASE WHEN pi.id IS NOT NULL THEN TRUE ELSE FALSE END AS selected
        FROM insumos i
        LEFT JOIN producto_insumo pi
          ON pi.id_insumo = i.id AND pi.id_producto = ?
        WHERE i.tipo_compra = 'INSUMOS'
        ORDER BY i.nombre
    `, id).Scan(&result).Error; err != nil {
        http.Error(w, "Error al consultar insumos", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}

type asignacionPI struct {
    ProductoID   uint    `json:"producto_id"`
    InsumoID     uint    `json:"insumo_id"`
    CantidadUsada float64 `json:"cantidad_usada"`
}

// AsignarInsumosAProducto reemplaza las relaciones producto_insumo para un producto.
func AsignarInsumosAProducto(w http.ResponseWriter, r *http.Request) {
    idStr := mux.Vars(r)["id"]
    var id uint
    if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
        http.Error(w, "ID de producto inválido", http.StatusBadRequest)
        return
    }

    var payload []asignacionPI
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        http.Error(w, "Body inválido", http.StatusBadRequest)
        return
    }

    tx := db.GDB.Begin()
    if err := tx.Where("id_producto = ?", id).Delete(&models.ProductoInsumo{}).Error; err != nil {
        tx.Rollback()
        http.Error(w, "Error al limpiar asignaciones", http.StatusInternalServerError)
        return
    }

    for _, it := range payload {
        // usar id de path como fuente de verdad
        if it.InsumoID == 0 || it.CantidadUsada <= 0 {
            continue
        }
        rec := models.ProductoInsumo{
            IDProducto:   id,
            IDInsumo:     it.InsumoID,
            CantidadUsada: it.CantidadUsada,
        }
        if err := tx.Create(&rec).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Error al guardar asignaciones", http.StatusInternalServerError)
            return
        }
    }

    if err := tx.Commit().Error; err != nil {
        http.Error(w, "Error al confirmar cambios", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusNoContent)
}

