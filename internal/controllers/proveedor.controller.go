package controllers

import (
	"backend-restaurant-delitto/internal/db"
	"backend-restaurant-delitto/internal/models"
	"backend-restaurant-delitto/internal/querys"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

type ProveedorDAO struct {
	ID              uint   `json:"id"`
	TipoProveedor   string `json:"tipo_proveedor"`
	Nombre          string `json:"nombre"`
	Telefono        string `json:"telefono"`
	Correo          string `json:"correo"`
	Direccion       string `json:"direccion"`
	CI              string `json:"ci"`
	NIT             string `json:"nit"`
	NombreEncargado string `json:"nombre_encargado"`
	Estado          string `json:"estado"`
}

type ProovedorModificado struct {
	TipoProveedor   string `json:"tipo_proveedor"`
	Nombre          string `json:"nombre"`
	Telefono        string `json:"telefono"`
	Correo          string `json:"correo"`
	Direccion       string `json:"direccion"`
	CI              string `json:"ci"`
	NIT             string `json:"nit"`
	NombreEncargado string `json:"nombre_encargado"`
	Estado          string `json:"estado"`
}

func ObtenerProveedores(w http.ResponseWriter, r *http.Request) {

	var proveedores []ProveedorDAO

	err := db.GDB.Raw(querys.Proovedores).Scan(&proveedores).Error
	if err != nil {
		http.Error(w, "Error en la consulta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(proveedores)
}

func ObtenerProveedor(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var proveedor ProveedorDAO

	err := db.GDB.Raw(querys.Proovedor, id).First(&proveedor).Error
	if err != nil {
		http.Error(w, "Error en la consulta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(proveedor)
}

func AgregarProveedor(w http.ResponseWriter, r *http.Request) {
	var proveedor ProovedorModificado

	if err := json.NewDecoder(r.Body).Decode(&proveedor); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Normalizar CI
	proveedor.CI = strings.TrimSpace(proveedor.CI)

	// Validar que CI sea obligatorio cuando no es Empresa
	if proveedor.TipoProveedor != "Empresa" && proveedor.CI == "" {
		http.Error(w, "CI es obligatorio para este tipo de proveedor", http.StatusBadRequest)
		return
	}

	// Validar unicidad de CI (si se envía)
	if proveedor.CI != "" {
		var count int64
		if err := db.GDB.Model(&models.Proveedor{}).Where("ci = ?", proveedor.CI).Count(&count).Error; err != nil {
			http.Error(w, "Error al validar CI", http.StatusInternalServerError)
			return
		}
		if count > 0 {
			http.Error(w, "El CI ya se encuentra registrado", http.StatusBadRequest)
			return
		}
	}

	nuevoProveedor := models.Proveedor{
		TipoProveedor:   proveedor.TipoProveedor,
		Nombre:          proveedor.Nombre,
		Telefono:        proveedor.Telefono,
		Correo:          proveedor.Correo,
		Direccion:       proveedor.Direccion,
		CI:              proveedor.CI,
		NIT:             proveedor.NIT,
		NombreEncargado: proveedor.NombreEncargado,
		Estado:          proveedor.Estado,
	}

	tx := db.GDB.Begin()
	if err := tx.Create(&nuevoProveedor).Error; err != nil {
		tx.Rollback()
		http.Error(w, "Error al agregar Proveedor", http.StatusInternalServerError)
		return
	}
	tx.Commit()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&nuevoProveedor)
}

func ModificarProveedor(w http.ResponseWriter, r *http.Request) {
	id_proveedor := mux.Vars(r)["id"]
	var proveedorExistente models.Proveedor

	err := db.GDB.Where("id = ?", id_proveedor).First(&proveedorExistente).Error
	if err != nil {
		http.Error(w, "Proveedor no encontrado", http.StatusNotFound)
		return
	}

	var proveedorActualizado ProovedorModificado
	if err := json.NewDecoder(r.Body).Decode(&proveedorActualizado); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Normalizar CI
	proveedorActualizado.CI = strings.TrimSpace(proveedorActualizado.CI)

	// Validar que CI sea obligatorio cuando no es Empresa
	if proveedorActualizado.TipoProveedor != "Empresa" && proveedorActualizado.CI == "" {
		http.Error(w, "CI es obligatorio para este tipo de proveedor", http.StatusBadRequest)
		return
	}

	// Validar unicidad de CI (si se envía), excluyendo el propio registro
	if proveedorActualizado.CI != "" {
		var count int64
		if err := db.GDB.Model(&models.Proveedor{}).
			Where("ci = ? AND id <> ?", proveedorActualizado.CI, id_proveedor).
			Count(&count).Error; err != nil {
			http.Error(w, "Error al validar CI", http.StatusInternalServerError)
			return
		}
		if count > 0 {
			http.Error(w, "El CI ya se encuentra registrado", http.StatusBadRequest)
			return
		}
	}

	// Cambios
	proveedorExistente.TipoProveedor = proveedorActualizado.TipoProveedor
	proveedorExistente.Nombre = proveedorActualizado.Nombre
	proveedorExistente.Telefono = proveedorActualizado.Telefono
	proveedorExistente.Correo = proveedorActualizado.Correo
	proveedorExistente.Direccion = proveedorActualizado.Direccion
	proveedorExistente.CI = proveedorActualizado.CI
	proveedorExistente.NIT = proveedorActualizado.NIT
	proveedorExistente.NombreEncargado = proveedorActualizado.NombreEncargado
	proveedorExistente.Estado = proveedorActualizado.Estado

	if err := db.GDB.Save(&proveedorExistente).Error; err != nil {
		http.Error(w, "Error al actualizar usuario", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&proveedorExistente)
}
