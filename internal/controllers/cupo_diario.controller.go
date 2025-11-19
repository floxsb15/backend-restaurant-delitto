package controllers

import (
    "backend-restaurant-delitto/internal/db"
    "backend-restaurant-delitto/internal/models"
    "encoding/json"
    "net/http"
    "time"
    "strconv"

    "github.com/gorilla/mux"
    "gorm.io/gorm"
)

type cupoRow struct {
    IDProducto uint    `json:"id_producto"`
    Nombre     string  `json:"nombre"`
    Categoria  string  `json:"categoria"`
    Cupo       *uint   `json:"cupo"`
    Vendido    uint    `json:"vendido"`
    Disponible *int    `json:"disponible"`
    Estado     string  `json:"estado"`
}

func parseFechaParam(r *http.Request) (time.Time, error) {
    q := r.URL.Query().Get("fecha")
    if q == "" {
        // default hoy, sin hora (UTC midnight boundary local)
        now := time.Now()
        y, m, d := now.Date()
        return time.Date(y, m, d, 0, 0, 0, 0, now.Location()), nil
    }
    t, err := time.Parse("2006-01-02", q)
    if err != nil { return time.Time{}, err }
    return t, nil
}

// ObtenerCuposDiarios lista productos del menú SIN stock vinculado, incluyendo cupo, vendido y disponible
func ObtenerCuposDiarios(w http.ResponseWriter, r *http.Request) {
    fecha, err := parseFechaParam(r)
    if err != nil { http.Error(w, "Parametro 'fecha' invalido (YYYY-MM-DD)", http.StatusBadRequest); return }

    // 1) Productos sin insumo y activos
    type prod struct { ID uint; Nombre string; Categoria string }
    var productos []prod
    if err := db.GDB.Raw(`
        select p.id, p.nombre, coalesce(cp.nombre,'Sin categoria') as categoria
        from productos p
        left join categoria_producto cp on cp.id = p.id_categoria
        where p.id_insumo is null and p.estado = true
        order by p.id asc
    `).Scan(&productos).Error; err != nil {
        http.Error(w, "Error cargando productos", http.StatusInternalServerError)
        return
    }
    if len(productos) == 0 {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode([]cupoRow{})
        return
    }

    // 2) Cupos para la fecha
    ids := make([]uint, 0, len(productos))
    for _, p := range productos { ids = append(ids, p.ID) }
    var cupos []models.CupoDiario
    if err := db.GDB.Where("fecha = ? AND id_producto IN ?", fecha.Format("2006-01-02"), ids).Find(&cupos).Error; err != nil {
        http.Error(w, "Error cargando cupos", http.StatusInternalServerError)
        return
    }
    cupoMap := make(map[uint]models.CupoDiario, len(cupos))
    for _, c := range cupos { cupoMap[c.IDProducto] = c }

    // 3) Vendido por producto (pendiente + completado)
    type vend struct { IDProducto uint; Vendido uint }
    var vendidos []vend
    if err := db.GDB.Raw(`
        select dp.id_producto, coalesce(sum(dp.cantidad),0) as vendido
        from detalle_pedido dp
        join pedidos pe on pe.id = dp.id_pedido
        where date(pe.fecha) = ? and lower(pe.estado) in ('pendiente','completado') and dp.id_producto in ?
        group by dp.id_producto
    `, fecha.Format("2006-01-02"), ids).Scan(&vendidos).Error; err != nil {
        http.Error(w, "Error calculando vendidos", http.StatusInternalServerError)
        return
    }
    vendMap := make(map[uint]uint, len(vendidos))
    for _, v := range vendidos { vendMap[v.IDProducto] = v.Vendido }

    // 4) Armar respuesta
    out := make([]cupoRow, 0, len(productos))
    for _, p := range productos {
        var cupoPtr *uint
        estado := "abierto"
        if c, ok := cupoMap[p.ID]; ok {
            cupo := c.Cupo
            cupoPtr = &cupo
            if c.Estado != "" { estado = c.Estado }
        }
        vendido := vendMap[p.ID]
        var disponiblePtr *int
        if cupoPtr != nil {
            disp := int(*cupoPtr) - int(vendido)
            if disp < 0 { disp = 0 }
            disponiblePtr = &disp
        }
        out = append(out, cupoRow{ IDProducto: p.ID, Nombre: p.Nombre, Categoria: p.Categoria, Cupo: cupoPtr, Vendido: vendido, Disponible: disponiblePtr, Estado: estado })
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(out)
}

type cupoSetMOD struct {
    Cupo   uint   `json:"cupo"`
    Estado string `json:"estado"`
}

// AsignarCupoDiario asigna/actualiza cupo y estado para un producto en una fecha
func AsignarCupoDiario(w http.ResponseWriter, r *http.Request) {
    idStr := mux.Vars(r)["id"]
    id64, err := strconv.ParseUint(idStr, 10, 64)
    if err != nil || id64 == 0 { http.Error(w, "ID inválido", http.StatusBadRequest); return }
    fecha, err := parseFechaParam(r)
    if err != nil { http.Error(w, "Parametro 'fecha' invalido (YYYY-MM-DD)", http.StatusBadRequest); return }

    var payload cupoSetMOD
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil { http.Error(w, "JSON inválido", http.StatusBadRequest); return }
    if payload.Estado == "" { payload.Estado = "abierto" }

    idProd := uint(id64)
    // upsert por (id_producto, fecha)
    var rec models.CupoDiario
    err = db.GDB.Transaction(func(tx *gorm.DB) error {
        if err := tx.Where("id_producto = ? AND fecha = ?", idProd, fecha.Format("2006-01-02")).First(&rec).Error; err != nil {
            if err == gorm.ErrRecordNotFound {
                rec = models.CupoDiario{ IDProducto: idProd, Fecha: fecha, Cupo: payload.Cupo, Estado: payload.Estado }
                return tx.Create(&rec).Error
            }
            return err
        }
        rec.Cupo = payload.Cupo
        rec.Estado = payload.Estado
        return tx.Save(&rec).Error
    })
    if err != nil { http.Error(w, "No se pudo asignar cupo", http.StatusInternalServerError); return }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(rec)
}

// AsignarCupoDiarioMasivo asigna/actualiza cupos para múltiples productos en una fecha
func AsignarCupoDiarioMasivo(w http.ResponseWriter, r *http.Request) {
    fecha, err := parseFechaParam(r)
    if err != nil { http.Error(w, "Parametro 'fecha' invalido (YYYY-MM-DD)", http.StatusBadRequest); return }
    var items []struct{ IDProducto uint `json:"id_producto"`; Cupo uint `json:"cupo"`; Estado string `json:"estado"` }
    if err := json.NewDecoder(r.Body).Decode(&items); err != nil { http.Error(w, "JSON inválido", http.StatusBadRequest); return }
    if len(items) == 0 { w.WriteHeader(http.StatusNoContent); return }

    err = db.GDB.Transaction(func(tx *gorm.DB) error {
        for _, it := range items {
            if it.IDProducto == 0 { continue }
            if it.Estado == "" { it.Estado = "abierto" }
            var rec models.CupoDiario
            if err := tx.Where("id_producto = ? AND fecha = ?", it.IDProducto, fecha.Format("2006-01-02")).First(&rec).Error; err != nil {
                if err == gorm.ErrRecordNotFound {
                    if e := tx.Create(&models.CupoDiario{ IDProducto: it.IDProducto, Fecha: fecha, Cupo: it.Cupo, Estado: it.Estado }).Error; e != nil { return e }
                } else { return err }
            } else {
                rec.Cupo = it.Cupo
                rec.Estado = it.Estado
                if e := tx.Save(&rec).Error; e != nil { return e }
            }
        }
        return nil
    })
    if err != nil { http.Error(w, "No se pudo aplicar asignación masiva", http.StatusInternalServerError); return }
    w.WriteHeader(http.StatusNoContent)
}

// HistorialCuposDiarios lista cupos por rango y/o producto incluyendo vendidos del día
func HistorialCuposDiarios(w http.ResponseWriter, r *http.Request) {
    fromStr := r.URL.Query().Get("from")
    toStr := r.URL.Query().Get("to")
    var from, to time.Time
    var err error
    if fromStr == "" || toStr == "" {
        today := time.Now()
        from = today.AddDate(0, 0, -7)
        to = today
    } else {
        from, err = time.Parse("2006-01-02", fromStr); if err != nil { http.Error(w, "Parametro 'from' invalido", http.StatusBadRequest); return }
        to, err = time.Parse("2006-01-02", toStr); if err != nil { http.Error(w, "Parametro 'to' invalido", http.StatusBadRequest); return }
    }
    var idProducto uint
    if v := r.URL.Query().Get("id_producto"); v != "" {
        if n, err := strconv.ParseUint(v, 10, 64); err == nil { idProducto = uint(n) }
    }

    type row struct { Fecha string `json:"fecha"`; IDProducto uint `json:"id_producto"`; Nombre string `json:"nombre"`; Categoria string `json:"categoria"`; Cupo uint `json:"cupo"`; Estado string `json:"estado"`; Vendido uint `json:"vendido"` }
    base := `
        with vendidos as (
            select dp.id_producto, date(pe.fecha) as fecha, coalesce(sum(dp.cantidad),0) as vendido
            from detalle_pedido dp join pedidos pe on pe.id = dp.id_pedido
            where date(pe.fecha) between ? and ?
            group by dp.id_producto, date(pe.fecha)
        )
        select to_char(c.fecha,'YYYY-MM-DD') as fecha, c.id_producto, p.nombre, coalesce(cp.nombre,'Sin categoria') as categoria,
               c.cupo, c.estado, coalesce(v.vendido,0) as vendido
        from cupos_diarios c
        join productos p on p.id = c.id_producto
        left join categoria_producto cp on cp.id = p.id_categoria
        left join vendidos v on v.id_producto = c.id_producto and v.fecha = c.fecha
    `
    args := []any{ from.Format("2006-01-02"), to.Format("2006-01-02") }
    if idProducto != 0 {
        base += " where c.id_producto = ?"
        args = append(args, idProducto)
    }
    base += " order by c.fecha desc, c.id_producto asc"

    var rows []row
    if err := db.GDB.Raw(base, args...).Scan(&rows).Error; err != nil { http.Error(w, "Error en historial", http.StatusInternalServerError); return }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(rows)
}

// DisponiblesCuposDiarios devuelve mapa de id_producto -> disponible (si tiene cupo y está abierto)
func DisponiblesCuposDiarios(w http.ResponseWriter, r *http.Request) {
    fecha, err := parseFechaParam(r)
    if err != nil { http.Error(w, "Parametro 'fecha' invalido (YYYY-MM-DD)", http.StatusBadRequest); return }

    // Tomar solo los cupos de la fecha en estado abierto
    var cupos []models.CupoDiario
    if err := db.GDB.Where("fecha = ? AND lower(estado) = ?", fecha.Format("2006-01-02"), "abierto").Find(&cupos).Error; err != nil {
        http.Error(w, "Error cargando cupos", http.StatusInternalServerError)
        return
    }
    if len(cupos) == 0 { w.Header().Set("Content-Type", "application/json"); w.Write([]byte("{}")); return }
    ids := make([]uint, 0, len(cupos))
    for _, c := range cupos { ids = append(ids, c.IDProducto) }

    type sold struct { IDProducto uint; Vendido uint }
    var vendidos []sold
    if err := db.GDB.Raw(`
        select dp.id_producto, coalesce(sum(dp.cantidad),0) as vendido
        from detalle_pedido dp join pedidos pe on pe.id = dp.id_pedido
        where date(pe.fecha) = ? and lower(pe.estado) in ('pendiente','completado') and dp.id_producto in ?
        group by dp.id_producto
    `, fecha.Format("2006-01-02"), ids).Scan(&vendidos).Error; err != nil {
        http.Error(w, "Error calculando vendidos", http.StatusInternalServerError)
        return
    }
    soldMap := make(map[uint]uint, len(vendidos))
    for _, v := range vendidos { soldMap[v.IDProducto] = v.Vendido }

    out := make(map[uint]int, len(cupos))
    for _, c := range cupos {
        vend := int(soldMap[c.IDProducto])
        disp := int(c.Cupo) - vend
        if disp < 0 { disp = 0 }
        out[c.IDProducto] = disp
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(out)
}

