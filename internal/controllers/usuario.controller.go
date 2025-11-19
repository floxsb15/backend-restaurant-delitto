package controllers

import (
	"backend-restaurant-delitto/internal/db"
	"backend-restaurant-delitto/internal/functions"
	"backend-restaurant-delitto/internal/models"
	"backend-restaurant-delitto/internal/querys"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gorilla/mux"
	"github.com/google/uuid"
)

type UsuarioDAO struct {
	ID       uint   `json:"id"`
	Nombre   string `json:"nombre"`
	Apellido string `json:"apellido"`
	CI       string `json:"ci"`
	Celular  string `json:"celular"`
	Usuario  string `json:"usuario"`
	Contra   string `json:"contra"`
	Foto     string `json:"foto"`
	Estado   string `json:"estado"`
	Rol      string `json:"rol"`
}

type UsuarioModificado struct {
    Nombre   string `json:"nombre"`
    Apellido string `json:"apellido"`
    CI       string `json:"ci"`
    Celular  string `json:"celular"`
    Usuario  string `json:"usuario"`
    Contra   string `json:"contra"`
    ContraActual string `json:"contraActual"`
    SelfChange bool   `json:"selfChange"`
    Estado   string `json:"estado"`
    Rol      string `json:"rol"`
    Foto     string `json:"foto"`
}

func saveBase64Image(data string, dir string, prefix string) (string, error) {
    parts := strings.SplitN(data, ",", 2)
    if len(parts) != 2 {
        return "", fmt.Errorf("formato base64 inválido")
    }
    header := parts[0]
    b64 := parts[1]
    ext := ".png"
    if strings.Contains(header, "image/jpeg") || strings.Contains(header, "image/jpg") { ext = ".jpg" }
    if strings.Contains(header, "image/png") { ext = ".png" }

    bytes, err := base64.StdEncoding.DecodeString(b64)
    if err != nil { return "", err }
    if err := os.MkdirAll(dir, 0755); err != nil { return "", err }
    name := fmt.Sprintf("%s-%s%s", prefix, uuid.New().String(), ext)
    path := filepath.Join(dir, name)
    if err := os.WriteFile(path, bytes, 0644); err != nil { return "", err }
    return path, nil
}

// reutiliza encodeImageToBase64 definido en producto.controller.go dentro del mismo paquete

// validatePassword checks if the password meets the criteria
func validatePassword(password string) bool {
	if len(password) < 8 {
		return false
	}
	if !regexp.MustCompile(`[a-zA-Z]`).MatchString(password) {
		return false
	}
	if !regexp.MustCompile(`[0-9]`).MatchString(password) {
		return false
	}
	return true
}

func ObtenerUsuarios(w http.ResponseWriter, r *http.Request) {

    var usuarios []UsuarioDAO

    err := db.GDB.Raw(querys.Usuarios).Scan(&usuarios).Error
    if err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }

    // Incluir foto como base64 en listado (si existe en disco)
    for i := range usuarios {
        if usuarios[i].Foto != "" && usuarios[i].Foto != "N/A" {
            if out, err := encodeImageToBase64(usuarios[i].Foto); err == nil {
                usuarios[i].Foto = out
            } else {
                usuarios[i].Foto = "N/A"
            }
        }
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(usuarios)
}

func ObtenerUsuario(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var usuario UsuarioDAO

	err := db.GDB.Raw(querys.Usuario, id).Scan(&usuario).Error
	if err != nil {
		http.Error(w, "Error en la consulta", http.StatusInternalServerError)
		return
	}

	// Codificar foto a base64 si existe en disco
	if usuario.Foto != "" && usuario.Foto != "N/A" {
		if out, err := encodeImageToBase64(usuario.Foto); err == nil {
			usuario.Foto = out
		} else {
			usuario.Foto = "N/A"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(usuario)
}

func AgregarUsuario(w http.ResponseWriter, r *http.Request) {
	var usuario UsuarioDAO

	if err := json.NewDecoder(r.Body).Decode(&usuario); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate password
	if !validatePassword(usuario.Contra) {
		http.Error(w, "La contraseña debe tener al menos 8 caracteres, incluyendo letras y números.", http.StatusBadRequest)
		return
	}

	nuevoEstado, err := functions.ActualizarEstado(usuario.Estado)
	if err != nil {
		http.Error(w, "Estado no valido", http.StatusBadRequest)
		return
	}
	nuevoRol, err := functions.ActualizarRol(usuario.Rol)
	if err != nil {
		http.Error(w, "Rol no valido:"+err.Error(), http.StatusBadRequest)
		return
	}

	// procesar foto si viene en base64
	fotoPath := "N/A"
	if strings.HasPrefix(usuario.Foto, "data:image/") {
		if p, err := saveBase64Image(usuario.Foto, "internal/images/usuarios", "usuario"); err == nil {
			fotoPath = p
		}
	}

	nuevoUsuario := models.Usuario{
		Nombre:   usuario.Nombre,
		Apellido: usuario.Apellido,
		CI:       usuario.CI,
		Celular:  usuario.Celular,
		Usuario:  usuario.Usuario,
		Contra:   usuario.Contra,
		Foto:     fotoPath,
		Estado:   nuevoEstado,
		IDRol:    nuevoRol,
	}

	tx := db.GDB.Begin()
	if err := tx.Create(&nuevoUsuario).Error; err != nil {
		tx.Rollback()
		http.Error(w, "Error al agregar Usuario", http.StatusInternalServerError)
		return
	}
	tx.Commit()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&nuevoUsuario)
}

func ModificarUsuario(w http.ResponseWriter, r *http.Request) {
	id_usuario := mux.Vars(r)["id"]
	var usuarioExistente models.Usuario

	err := db.GDB.Where("id = ?", id_usuario).First(&usuarioExistente).Error
	if err != nil {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}

	var usuarioActualizado UsuarioModificado
	if err := json.NewDecoder(r.Body).Decode(&usuarioActualizado); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Validate password if provided
    if usuarioActualizado.Contra != "" {
        // Verificar contraseña actual solo en cambio de clave propio
        if usuarioActualizado.SelfChange {
            if usuarioActualizado.ContraActual == "" || usuarioActualizado.ContraActual != usuarioExistente.Contra {
                http.Error(w, "La contrase\\u00f1a actual no coincide", http.StatusBadRequest)
                return
            }
        }
		if !validatePassword(usuarioActualizado.Contra) {
			http.Error(w, "La contraseña debe tener al menos 8 caracteres, incluyendo letras y números.", http.StatusBadRequest)
			return
		}
		usuarioExistente.Contra = usuarioActualizado.Contra
	}

	// Cambios
	usuarioExistente.Nombre = usuarioActualizado.Nombre
	usuarioExistente.Apellido = usuarioActualizado.Apellido
	usuarioExistente.CI = usuarioActualizado.CI
	usuarioExistente.Celular = usuarioActualizado.Celular
	usuarioExistente.Usuario = usuarioActualizado.Usuario

	// Foto: si llega base64, reemplazar y eliminar la anterior si corresponde
	if strings.HasPrefix(usuarioActualizado.Foto, "data:image/") {
		if usuarioExistente.Foto != "" && usuarioExistente.Foto != "N/A" {
			_ = os.Remove(usuarioExistente.Foto)
		}
		if p, err := saveBase64Image(usuarioActualizado.Foto, "internal/images/usuarios", "usuario"); err == nil {
			usuarioExistente.Foto = p
		}
	}
	nuevoEstado, err := functions.ActualizarEstado(usuarioActualizado.Estado)
	if err != nil {
		http.Error(w, "Estado no valido", http.StatusBadRequest)
		return
	}
	usuarioExistente.Estado = nuevoEstado
	nuevoRol, err := functions.ActualizarRol(usuarioActualizado.Rol)
	if err != nil {
		http.Error(w, "Rol no valido", http.StatusBadRequest)
		return
	}
	usuarioExistente.IDRol = nuevoRol

	if err := db.GDB.Save(&usuarioExistente).Error; err != nil {
		http.Error(w, "Error al actualizar usuario", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&usuarioExistente)
}

