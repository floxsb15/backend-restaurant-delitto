package controllers

import (
    "backend-restaurant-delitto/internal/db"
    "backend-restaurant-delitto/internal/functions"
    "backend-restaurant-delitto/internal/models"
    "backend-restaurant-delitto/internal/querys"
    "encoding/json"
    "net/http"

    "github.com/gorilla/mux"
)

type CategoriaReventaDAO struct {
    ID          uint   `json:"id"`
    Nombre      string `json:"nombre"`
    Descripcion string `json:"descripcion"`
    Estado      string `json:"estado"`
}

type CategoriaReventaMOD struct {
    Nombre      string `json:"nombre"`
    Descripcion string `json:"descripcion"`
    Estado      string `json:"estado"`
}

func ObtenerCategoriasReventa(w http.ResponseWriter, r *http.Request) {
    categorias := make([]CategoriaReventaDAO, 0)
    if err := db.GDB.Raw(querys.CategoriasReventa).Scan(&categorias).Error; err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(categorias)
}

func ObtenerCategoriaReventa(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    var categoria CategoriaReventaMOD
    if err := db.GDB.Raw(querys.CategoriaReventaByID, id).Scan(&categoria).Error; err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(categoria)
}

func AgregarCategoriaReventa(w http.ResponseWriter, r *http.Request) {
    var categoria CategoriaReventaMOD
    if err := json.NewDecoder(r.Body).Decode(&categoria); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    nuevoEstado, err := functions.ActualizarEstado(categoria.Estado)
    if err != nil {
        http.Error(w, "Estado no valido", http.StatusBadRequest)
        return
    }
    nuevaCategoria := models.CategoriaReventa{
        Nombre:      categoria.Nombre,
        Descripcion: categoria.Descripcion,
        Estado:      nuevoEstado,
    }
    tx := db.GDB.Begin()
    if err := tx.Create(&nuevaCategoria).Error; err != nil {
        tx.Rollback()
        http.Error(w, "Error al agregar Categoria", http.StatusInternalServerError)
        return
    }
    if err := tx.Commit().Error; err != nil {
        http.Error(w, "Error al confirmar cambios", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(categoria)
}

func ModificarCategoriaReventa(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    var categoriaExistente models.CategoriaReventa
    if err := db.GDB.Where("id = ?", id).First(&categoriaExistente).Error; err != nil {
        http.Error(w, "Categoria no encontrada", http.StatusNotFound)
        return
    }
    var categoriaActualizado CategoriaReventaMOD
    if err := json.NewDecoder(r.Body).Decode(&categoriaActualizado); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    categoriaExistente.Nombre = categoriaActualizado.Nombre
    categoriaExistente.Descripcion = categoriaActualizado.Descripcion
    nuevoEstado, err := functions.ActualizarEstado(categoriaActualizado.Estado)
    if err != nil {
        http.Error(w, "Estado no valido", http.StatusBadRequest)
        return
    }
    categoriaExistente.Estado = nuevoEstado
    if err := db.GDB.Save(&categoriaExistente).Error; err != nil {
        http.Error(w, "Error al actualizar Categoria", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(&categoriaExistente)
}

