package controllers

import (
	"backend-restaurant-delitto/internal/db"
	"backend-restaurant-delitto/internal/models"
	"backend-restaurant-delitto/internal/querys"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type TypeInsumo struct {
    ID              uint   `json:"id"`
    Nombre          string `json:"nombre"`
    StockActual     float64   `json:"stock_actual"`
    StockMinimo     float64   `json:"stock_minimo"`
    UnidadMedida    string `json:"unidad_medida"`
    TipoCompra      string `json:"tipo_compra"`
    PrecioReventa   float64 `json:"precio_reventa"`
    IDProveedor     uint   `json:"id_proveedor"`
    NombreProveedor string `json:"nombre_proveedor"`
    IDCategoria     uint   `json:"id_categoria"`
    NombreCategoria string `json:"nombre_categoria"`
}

type TypeModificadoInsumo struct {
    Nombre       string `json:"nombre"`
    StockActual  float64   `json:"stock_actual"`
    StockMinimo  float64   `json:"stock_minimo"`
    UnidadMedida string `json:"unidad_medida"`
    TipoCompra   string `json:"tipo_compra"`
    PrecioReventa float64 `json:"precio_reventa"`
    IDProveedor  uint   `json:"id_proveedor"`
    IDCategoria  uint   `json:"id_categoria"`
}

func ObtenerInsumos(w http.ResponseWriter, r *http.Request) {
    var insumos []TypeInsumo

    categoriaID := r.URL.Query().Get("categoria_id")
    tipoCompra := r.URL.Query().Get("tipo_compra")
    var err error
    if categoriaID != "" && tipoCompra != "" {
        err = db.GDB.Raw(querys.InsumosPorCategoriaYTipo, categoriaID, tipoCompra).Scan(&insumos).Error
    } else if categoriaID != "" {
        err = db.GDB.Raw(querys.InsumosPorCategoria, categoriaID).Scan(&insumos).Error
    } else if tipoCompra != "" {
        err = db.GDB.Raw(querys.InsumosPorTipo, tipoCompra).Scan(&insumos).Error
    } else {
        err = db.GDB.Raw(querys.Insumos).Scan(&insumos).Error
    }
    if err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(insumos)
}

func ObtenerInsumo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var insumo TypeInsumo

	err := db.GDB.Raw(querys.Insumo, id).Scan(&insumo).Error
	if err != nil {
		http.Error(w, "Error en la consulta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(insumo)
}

func AgregarInsumo(w http.ResponseWriter, r *http.Request) {
    var insumo models.Insumo

    if err := json.NewDecoder(r.Body).Decode(&insumo); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    if insumo.TipoCompra == "" {
        insumo.TipoCompra = "INSUMOS"
    }

    if insumo.IDCategoria == 0 {
        http.Error(w, "Categoria requerida.", http.StatusBadRequest)
        return
    }

    // Validar que la categoría exista según el tipo de compra
    if insumo.TipoCompra == "PRODUCTOS" {
        var cat models.CategoriaReventa
        if err := db.GDB.Where("id = ?", insumo.IDCategoria).First(&cat).Error; err != nil {
            http.Error(w, "Categoria no válida para el tipo seleccionado.", http.StatusBadRequest)
            return
        }
    } else {
        var cat models.CategoriaInsumo
        if err := db.GDB.Where("id = ?", insumo.IDCategoria).First(&cat).Error; err != nil {
            http.Error(w, "Categoria no válida para el tipo seleccionado.", http.StatusBadRequest)
            return
        }
    }

	tx := db.GDB.Begin()
	if err := tx.Create(&insumo).Error; err != nil {
		tx.Rollback()
		http.Error(w, "Error al agregar Insumo", http.StatusInternalServerError)
		return
	}
	tx.Commit()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(insumo)
}

func ModificarInsumo(w http.ResponseWriter, r *http.Request) {
	id_insumo := mux.Vars(r)["id"]
	var insumoExistente models.Insumo

	err := db.GDB.Where("id = ?", id_insumo).First(&insumoExistente).Error
	if err != nil {
		http.Error(w, "Insumo no encontrado", http.StatusNotFound)
		return
	}

    var insumoActualizado TypeModificadoInsumo
    if err := json.NewDecoder(r.Body).Decode(&insumoActualizado); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    if insumoActualizado.IDCategoria == 0 {
        http.Error(w, "Categoria requerida.", http.StatusBadRequest)
        return
    }

    // Validar categoría según tipo de compra objetivo
    tipoObjetivo := insumoActualizado.TipoCompra
    if tipoObjetivo == "" {
        tipoObjetivo = "INSUMOS"
    }
    if tipoObjetivo == "PRODUCTOS" {
        var cat models.CategoriaReventa
        if err := db.GDB.Where("id = ?", insumoActualizado.IDCategoria).First(&cat).Error; err != nil {
            http.Error(w, "Categoria no válida para el tipo seleccionado.", http.StatusBadRequest)
            return
        }
    } else {
        var cat models.CategoriaInsumo
        if err := db.GDB.Where("id = ?", insumoActualizado.IDCategoria).First(&cat).Error; err != nil {
            http.Error(w, "Categoria no válida para el tipo seleccionado.", http.StatusBadRequest)
            return
        }
    }

	// Cambios
	insumoExistente.Nombre = insumoActualizado.Nombre
	insumoExistente.StockActual = insumoActualizado.StockActual
	insumoExistente.StockMinimo = insumoActualizado.StockMinimo
    insumoExistente.UnidadMedida = insumoActualizado.UnidadMedida
    if insumoActualizado.TipoCompra == "" {
        insumoExistente.TipoCompra = "INSUMOS"
    } else {
        insumoExistente.TipoCompra = insumoActualizado.TipoCompra
    }
    insumoExistente.PrecioReventa = insumoActualizado.PrecioReventa
    insumoExistente.IDProveedor = insumoActualizado.IDProveedor
    insumoExistente.IDCategoria = insumoActualizado.IDCategoria

    if err := db.GDB.Save(&insumoExistente).Error; err != nil {
        http.Error(w, "Error al actualizar Insumo", http.StatusInternalServerError)
        return
    }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&insumoExistente)
}
