package controllers

import (
	"backend-restaurant-delitto/internal/db"
	"backend-restaurant-delitto/internal/functions"
	"backend-restaurant-delitto/internal/models"
	"backend-restaurant-delitto/internal/querys"
	"encoding/base64"
	"encoding/json"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type ProductoDAO struct {
    ID          uint    `json:"id"`
    Nombre      string  `json:"nombre"`
    Descripcion string  `json:"descripcion"`
    Precio      float64 `json:"precio" format:"%.2f"`
    Imagen      string  `json:"imagen"`
    Estado      string  `json:"estado"`
    Categoria   string  `json:"categoria"`
    IDInsumo    *uint   `json:"id_insumo"`
    Insumo      string  `json:"insumo"`
    ConsumoPorUnidad float64 `json:"consumo_por_unidad"`
}

type ProductoMOD struct {
    Nombre      string  `json:"nombre"`
    Descripcion string  `json:"descripcion"`
    Precio      float64 `json:"precio" format:"%.2f"`
    Imagen      string  `json:"imagen"`
    Estado      string  `json:"estado"`
    Categoria   string  `json:"categoria"`
    IDInsumo    sql.NullInt64   `json:"id_insumo"`
    Insumo      string  `json:"insumo"`
    ConsumoPorUnidad float64 `json:"consumo_por_unidad"`
}

func encodeImageToBase64(path string) (string, error) {
	imgBytes, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	mimeType := "image/jpeg"
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".png":
		mimeType = "image/png"
	case ".jpg":
		mimeType = "image/jpg"
	case ".jpeg":
		mimeType = "image/jpeg"
	default:
		mimeType = "application/octet-stream"
	}

	encoded := base64.StdEncoding.EncodeToString(imgBytes)
	return fmt.Sprintf("data:%s;base64,%s", mimeType, encoded), nil
}

func ObtenerProductos(w http.ResponseWriter, r *http.Request) {
    var productosRaw []struct{
        ID uint
        Nombre string
        Descripcion string
        Precio float64
        Imagen string
        Estado string
        Categoria string
        IDInsumo sql.NullInt64
        Insumo string
        ConsumoPorUnidad float64
    }

    err := db.GDB.Raw(querys.Productos).Scan(&productosRaw).Error
    if err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }

    productos := make([]ProductoDAO, 0, len(productosRaw))
    for _, p := range productosRaw {
        out := ProductoDAO{
            ID: p.ID,
            Nombre: p.Nombre,
            Descripcion: p.Descripcion,
            Precio: p.Precio,
            Imagen: p.Imagen,
            Estado: p.Estado,
            Categoria: p.Categoria,
            Insumo: p.Insumo,
            ConsumoPorUnidad: p.ConsumoPorUnidad,
        }
        if p.IDInsumo.Valid {
            tmp := uint(p.IDInsumo.Int64)
            out.IDInsumo = &tmp
        }
        if out.Imagen != "N/A" {
            encodeImagen, err := encodeImageToBase64(out.Imagen)
            if err == nil {
                out.Imagen = encodeImagen
            } else {
                out.Imagen = "N/A"
            }
        }
        productos = append(productos, out)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(productos)
}

// ObtenerProductosPaginado retorna productos paginados y el total de registros
func ObtenerProductosPaginado(w http.ResponseWriter, r *http.Request) {
    // Parse query params: page (1-based) and limit
    pageStr := r.URL.Query().Get("page")
    limitStr := r.URL.Query().Get("limit")

    page := 1
    limit := 10
    if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
        page = p
    }
    if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
        limit = l
    }

    offset := (page - 1) * limit

    // Total de registros
    var total int64
    if err := db.GDB.Table("productos").Count(&total).Error; err != nil {
        http.Error(w, "Error al contar productos", http.StatusInternalServerError)
        return
    }

    // Obtener página de productos
    var productosRaw []struct{
        ID uint
        Nombre string
        Descripcion string
        Precio float64
        Imagen string
        Estado string
        Categoria string
        IDInsumo sql.NullInt64
        Insumo string
        ConsumoPorUnidad float64
    }
    // Usar la query de listado y agregar limit/offset
    raw := strings.TrimSuffix(querys.Productos, ";") + " limit ? offset ?"
    if err := db.GDB.Raw(raw, limit, offset).Scan(&productosRaw).Error; err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }

    productos := make([]ProductoDAO, 0, len(productosRaw))
    for _, producto := range productosRaw {
        out := ProductoDAO{
            ID: producto.ID,
            Nombre: producto.Nombre,
            Descripcion: producto.Descripcion,
            Precio: producto.Precio,
            Imagen: producto.Imagen,
            Estado: producto.Estado,
            Categoria: producto.Categoria,
            ConsumoPorUnidad: producto.ConsumoPorUnidad,
        }
        if producto.IDInsumo.Valid {
            tmp := uint(producto.IDInsumo.Int64)
            out.IDInsumo = &tmp
        }
        out.Insumo = producto.Insumo

        if out.Imagen != "N/A" {
            encodeImagen, err := encodeImageToBase64(producto.Imagen)
            if err == nil {
                out.Imagen = encodeImagen
            } else {
                out.Imagen = "N/A"
            }
        }
        productos = append(productos, out)
    }

    type resp struct {
        Data  []ProductoDAO `json:"data"`
        Total int64         `json:"total"`
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp{Data: productos, Total: total})
}

func ObtenerProducto(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var producto ProductoMOD

	err := db.GDB.Raw(querys.Producto, id).Scan(&producto).Error
	if err != nil {
		http.Error(w, "No existe el producto", http.StatusInternalServerError)
		return
	}

	if producto.Imagen != "N/A" {
		encodeImagen, err := encodeImageToBase64(producto.Imagen)
		if err == nil {
			producto.Imagen = encodeImagen
		} else {
			producto.Imagen = "N/A"
		}
	}

	// Normalizar id_insumo a número o null
	var idInsumoPtr *uint
	if producto.IDInsumo.Valid {
		tmp := uint(producto.IDInsumo.Int64)
		idInsumoPtr = &tmp
	}

out := struct {
        Nombre      string   `json:"nombre"`
        Descripcion string   `json:"descripcion"`
        Precio      float64  `json:"precio"`
        Imagen      string   `json:"imagen"`
        Estado      string   `json:"estado"`
        Categoria   string   `json:"categoria"`
        IDInsumo    *uint    `json:"id_insumo"`
        Insumo      string   `json:"insumo"`
        ConsumoPorUnidad float64 `json:"consumo_por_unidad"`
    }{
        Nombre: producto.Nombre,
        Descripcion: producto.Descripcion,
        Precio: producto.Precio,
        Imagen: producto.Imagen,
        Estado: producto.Estado,
        Categoria: producto.Categoria,
        IDInsumo: idInsumoPtr,
        Insumo: producto.Insumo,
        ConsumoPorUnidad: producto.ConsumoPorUnidad,
    }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func AgregarProducto(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Error al parsear el formulario", http.StatusInternalServerError)
		return
	}

	direccionImagen := "N/A"
	file, handler, err := r.FormFile("foto")
	if err == nil {
		defer file.Close()

		nombreImagen := fmt.Sprintf("producto-%s%s", uuid.New().String(), filepath.Ext(handler.Filename))
		rutaImagen := "internal/images/productos/" + nombreImagen

		outFile, err := os.Create(rutaImagen)
		if err != nil {
			http.Error(w, "Error al guardar la foto", http.StatusInternalServerError)
			return
		}
		defer outFile.Close()

		_, err = io.Copy(outFile, file)
		if err != nil {
			http.Error(w, "Error al escribir la foto", http.StatusInternalServerError)
			return
		}

		direccionImagen = rutaImagen
	} else if err != http.ErrMissingFile {
		http.Error(w, "Error al obtener la foto: "+err.Error(), http.StatusInternalServerError)
		return
	}

	nuevoPrecio, err := strconv.ParseFloat(r.FormValue("precio"), 64)
	if err != nil {
		http.Error(w, "Precio no valido", http.StatusBadRequest)
		return
	}
	nuevoEstado, err := functions.ActualizarEstado(r.FormValue("estado"))
	if err != nil {
		http.Error(w, "Estado no valido", http.StatusBadRequest)
		return
	}

	nuevoIdCategoria, err := strconv.ParseInt(r.FormValue("id_categoria"), 10, 64)
	if err != nil {
		http.Error(w, "ID no valida", http.StatusBadRequest)
		return
	}

    nuevoProducto := models.Producto{
        Nombre:      r.FormValue("nombre"),
        Descripcion: r.FormValue("descripcion"),
        Precio:      nuevoPrecio,
        Imagen:      direccionImagen,
        Estado:      nuevoEstado,
        IDCategoria: uint(nuevoIdCategoria),
    }

    // id_insumo opcional
    if v := r.FormValue("id_insumo"); v != "" {
        if idIns, err := strconv.ParseUint(v, 10, 64); err == nil && idIns > 0 {
            // usar NullInt64 en el modelo
            nuevoProducto.IDInsumo.Int64 = int64(idIns)
            nuevoProducto.IDInsumo.Valid = true
        }
    }

    // consumo_por_unidad opcional
    if v := r.FormValue("consumo_por_unidad"); v != "" {
        if cu, err := strconv.ParseFloat(v, 64); err == nil && cu >= 0 {
            nuevoProducto.ConsumoPorUnidad = cu
        }
    }

	tx := db.GDB.Begin()
	if err := tx.Create(&nuevoProducto).Error; err != nil {
		tx.Rollback()
		http.Error(w, "Error al guardar el producto: "+err.Error(), http.StatusInternalServerError)
		_ = os.Remove(direccionImagen)
		return
	}
	tx.Commit()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(nuevoProducto)
}

func ModificarProducto(w http.ResponseWriter, r *http.Request) {
	id_producto := mux.Vars(r)["id"]
	var productoExistente models.Producto

	err := db.GDB.Where("id = ?", id_producto).First(&productoExistente).Error
	if err != nil {
		http.Error(w, "Producto no encontrado", http.StatusNotFound)
		return
	}

	err = r.ParseMultipartForm(10 << 20) // 10MB
	if err != nil {
		http.Error(w, "Error al parsear el formulario: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validar si el nombre del producto ya existe
	nombre := r.FormValue("nombre")
	var productoExistenteNombre models.Producto
	if err := db.GDB.Where("nombre = ?", nombre).First(&productoExistenteNombre).Error; err == nil {
		if productoExistenteNombre.ID != productoExistente.ID {
			http.Error(w, "Este nombre ya existe", http.StatusBadRequest)
			return
		}
	}

	file, handler, err := r.FormFile("foto")
	if err == nil {
		defer file.Close()

		if productoExistente.Imagen != "" && productoExistente.Imagen != "N/A" {
			_ = os.Remove(productoExistente.Imagen) // ignorar error si no existe
		}

		nombreImagen := fmt.Sprintf("producto-%s%s", uuid.New().String(), filepath.Ext(handler.Filename))
		rutaImagen := "internal/images/productos/" + nombreImagen

		outFile, err := os.Create(rutaImagen)
		if err != nil {
			http.Error(w, "Error al guardar la nueva foto", http.StatusInternalServerError)
			return
		}
		defer outFile.Close()

		if _, err := io.Copy(outFile, file); err != nil {
			http.Error(w, "Error al escribir la nueva foto", http.StatusInternalServerError)
			return
		}

		productoExistente.Imagen = rutaImagen
	} else if err != http.ErrMissingFile {
		http.Error(w, "Error al procesar la foto: "+err.Error(), http.StatusBadRequest)
		return
	}

    productoExistente.Nombre = r.FormValue("nombre")
    productoExistente.Descripcion = r.FormValue("descripcion")
    nuevoPrecio, err := strconv.ParseFloat(r.FormValue("precio"), 64)
	if err != nil {
		http.Error(w, "Precio invalido", http.StatusBadRequest)
		return
	}
	productoExistente.Precio = nuevoPrecio
	nuevoEstado, err := functions.ActualizarEstado(r.FormValue("estado"))
	if err != nil {
		http.Error(w, "Estado no valido", http.StatusBadRequest)
		return
	}
	productoExistente.Estado = nuevoEstado
	nuevaCategoria, err := strconv.ParseInt(r.FormValue("id_categoria"), 10, 64)
	if err != nil {
		http.Error(w, "Categoria no valida", http.StatusBadRequest)
		return
	}
    productoExistente.IDCategoria = uint(nuevaCategoria)

    // id_insumo opcional
    if v := r.FormValue("id_insumo"); v != "" {
        if idIns, err := strconv.ParseUint(v, 10, 64); err == nil && idIns > 0 {
            productoExistente.IDInsumo.Int64 = int64(idIns)
            productoExistente.IDInsumo.Valid = true
        } else {
            // limpiar vínculo
            productoExistente.IDInsumo.Valid = false
            productoExistente.IDInsumo.Int64 = 0
        }
    }

    // consumo_por_unidad opcional
    if v := r.FormValue("consumo_por_unidad"); v != "" {
        if cu, err := strconv.ParseFloat(v, 64); err == nil && cu >= 0 {
            productoExistente.ConsumoPorUnidad = cu
        }
    }

	if err := db.GDB.Save(&productoExistente).Error; err != nil {
		http.Error(w, "Error al actualizar producto", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(productoExistente)
}
