package controllers

import (
    "backend-restaurant-delitto/internal/db"
    "backend-restaurant-delitto/internal/models"
    "backend-restaurant-delitto/internal/querys"
    "encoding/json"
    "net/http"

    "github.com/gorilla/mux"
)

type ClienteDAO struct {
    ID          uint   `json:"id"`
    Nombre      string `json:"nombre"`
    RazonSocial string `json:"razon_social"`
    Email       string `json:"email"`
    Telefono    string `json:"telefono"`
    Nit         string `json:"nit"`
}

type ClienteInput struct {
    Nombre      string `json:"nombre"`
    RazonSocial string `json:"razon_social"`
    Email       string `json:"email"`
    Telefono    string `json:"telefono"`
    Nit         string `json:"nit"`
}

func ObtenerClientes(w http.ResponseWriter, r *http.Request) {
    var clientes []ClienteDAO
    if err := db.GDB.Raw(querys.Clientes).Scan(&clientes).Error; err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(clientes)
}

func ObtenerCliente(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    var cliente ClienteDAO
    if err := db.GDB.Raw(querys.ClienteByID, id).First(&cliente).Error; err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(cliente)
}

func AgregarCliente(w http.ResponseWriter, r *http.Request) {
    var in ClienteInput
    if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    nuevo := models.Cliente{
        Nombre:      in.Nombre,
        RazonSocial: in.RazonSocial,
        Email:       in.Email,
        Telefono:    in.Telefono,
        Nit:         in.Nit,
    }

    tx := db.GDB.Begin()
    if err := tx.Create(&nuevo).Error; err != nil {
        tx.Rollback()
        http.Error(w, "Error al agregar Cliente", http.StatusInternalServerError)
        return
    }
    tx.Commit()

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(&nuevo)
}

func ModificarCliente(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    var existente models.Cliente
    if err := db.GDB.Where("id = ?", id).First(&existente).Error; err != nil {
        http.Error(w, "Cliente no encontrado", http.StatusNotFound)
        return
    }

    var in ClienteInput
    if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    existente.Nombre = in.Nombre
    existente.RazonSocial = in.RazonSocial
    existente.Email = in.Email
    existente.Telefono = in.Telefono
    existente.Nit = in.Nit

    if err := db.GDB.Save(&existente).Error; err != nil {
        http.Error(w, "Error al actualizar cliente", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(&existente)
}

func EliminarCliente(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    if err := db.GDB.Delete(&models.Cliente{}, id).Error; err != nil {
        http.Error(w, "Error al eliminar cliente", http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}
