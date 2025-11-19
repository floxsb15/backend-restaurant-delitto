package controllers

import (
    "backend-restaurant-delitto/internal/db"
    "backend-restaurant-delitto/internal/querys"
    "encoding/json"
    "net/http"
    "time"
)

type GastoInsumoRow struct {
    ID         uint    `json:"id"`
    Nombre     string  `json:"nombre"`
    TipoCompra string  `json:"tipo_compra"`
    Cantidad   float64 `json:"cantidad"`
    CostoTotal float64 `json:"costo_total"`
    PrecioReventaUnit float64 `json:"precio_reventa_unit"`
    PrecioCompraUnit  float64 `json:"precio_compra_unit"`
    PrecioTotal float64 `json:"precio_total"`
    Ganancia    float64 `json:"ganancia"`
}

type GastosInsumosResp struct {
    From string          `json:"from"`
    To   string          `json:"to"`
    Data []GastoInsumoRow `json:"data"`
}

func ObtenerGastosInsumos(w http.ResponseWriter, r *http.Request) {
    // Parse filtros: day (YYYY-MM-DD) o from/to (YYYY-MM-DD)
    q := r.URL.Query()
    day := q.Get("day")
    from := q.Get("from")
    to := q.Get("to")
    weekOf := q.Get("week_of") // opcional: calcula lunes-domingo de esa fecha

    var fromTime, toTime time.Time
    loc := time.Local
    layout := "2006-01-02"

    if day != "" {
        d, _ := time.ParseInLocation(layout, day, loc)
        fromTime = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
        toTime = time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, loc)
    } else if weekOf != "" {
        d, _ := time.ParseInLocation(layout, weekOf, loc)
        // Calcular lunes (Week starts Monday)
        weekday := int(d.Weekday())
        if weekday == 0 { // Sunday
            weekday = 7
        }
        monday := d.AddDate(0, 0, -(weekday-1))
        sunday := monday.AddDate(0, 0, 6)
        fromTime = time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, loc)
        toTime = time.Date(sunday.Year(), sunday.Month(), sunday.Day(), 23, 59, 59, 0, loc)
    } else if from != "" && to != "" {
        f, _ := time.ParseInLocation(layout, from, loc)
        t, _ := time.ParseInLocation(layout, to, loc)
        fromTime = time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, loc)
        toTime = time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, loc)
    } else {
        // Default: hoy
        d := time.Now()
        fromTime = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
        toTime = time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, loc)
    }

    var rows []GastoInsumoRow
    if err := db.GDB.Raw(querys.GastosInsumosRango, fromTime, toTime).Scan(&rows).Error; err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }

    resp := GastosInsumosResp{
        From: fromTime.Format(layout),
        To:   toTime.Format(layout),
        Data: rows,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

type SerieDia struct {
    Day   string  `json:"day"`
    Total float64 `json:"total"`
}

type GastosInsumosSerieResp struct {
    From string     `json:"from"`
    To   string     `json:"to"`
    Data []SerieDia `json:"data"`
}

// ObtenerGastosInsumosSerie devuelve una serie diaria de gastos entre from/to (YYYY-MM-DD)
func ObtenerGastosInsumosSerie(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    from := q.Get("from")
    to := q.Get("to")

    layout := "2006-01-02"
    if from == "" || to == "" {
        today := time.Now()
        fromTime := today.AddDate(0, 0, -6)
        from = fromTime.Format(layout)
        to = today.Format(layout)
    } else {
        if _, err := time.Parse(layout, from); err != nil {
            http.Error(w, "Parametro 'from' invalido, formato YYYY-MM-DD", http.StatusBadRequest)
            return
        }
        if _, err := time.Parse(layout, to); err != nil {
            http.Error(w, "Parametro 'to' invalido, formato YYYY-MM-DD", http.StatusBadRequest)
            return
        }
    }

    var serie []SerieDia
    if err := db.GDB.Raw(querys.GastosInsumosSeriePorDia, from, to).Scan(&serie).Error; err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }

    resp := GastosInsumosSerieResp{From: from, To: to, Data: serie}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}
