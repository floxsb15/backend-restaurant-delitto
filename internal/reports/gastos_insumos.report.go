package reports

import (
    "backend-restaurant-delitto/internal/db"
    "backend-restaurant-delitto/internal/querys"
    "fmt"
    "net/http"
    "time"

    "github.com/johnfercher/maroto/v2"
    "github.com/johnfercher/maroto/v2/pkg/components/line"
    "github.com/johnfercher/maroto/v2/pkg/components/text"
    "github.com/johnfercher/maroto/v2/pkg/config"
    "github.com/johnfercher/maroto/v2/pkg/consts/align"
    "github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
    "github.com/johnfercher/maroto/v2/pkg/core"
    "github.com/johnfercher/maroto/v2/pkg/props"
)

type gastoInsumoRow struct {
    Nombre     string  `json:"nombre"`
    TipoCompra string  `json:"tipo_compra"`
    Cantidad   float64 `json:"cantidad"`
    CostoTotal float64 `json:"costo_total"`
    PrecioReventaUnit float64 `json:"precio_reventa_unit"`
    PrecioCompraUnit  float64 `json:"precio_compra_unit"`
    PrecioTotal float64 `json:"precio_total"`
    Ganancia    float64 `json:"ganancia"`
}

// Datos de resumen para el encabezado del PDF
type topProveedor struct {
    Nombre string  `json:"nombre"`
    Total  float64 `json:"total"`
}

func ReporteGastosInsumos(w http.ResponseWriter, r *http.Request) {
    m, filename, err := makePDFGastosInsumos(r)
    if err != nil {
        http.Error(w, "Error: "+err.Error(), http.StatusInternalServerError)
        return
    }

    doc, err := m.Generate()
    if err != nil {
        http.Error(w, "Error al generar pdf: "+err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/pdf")
    w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
    if _, err := w.Write(doc.GetBytes()); err != nil {
        http.Error(w, "Error escribiendo PDF en la respuesta", http.StatusInternalServerError)
        return
    }
}

func makePDFGastosInsumos(r *http.Request) (core.Maroto, string, error) {
    // Parse periodo igual al JSON de gastos
    q := r.URL.Query()
    day := q.Get("day")
    from := q.Get("from")
    to := q.Get("to")
    weekOf := q.Get("week_of")

    var fromTime, toTime time.Time
    loc := time.Local
    layout := "2006-01-02"

    if day != "" {
        d, _ := time.ParseInLocation(layout, day, loc)
        fromTime = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
        toTime = time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, loc)
    } else if weekOf != "" {
        d, _ := time.ParseInLocation(layout, weekOf, loc)
        weekday := int(d.Weekday())
        if weekday == 0 { weekday = 7 }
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
        d := time.Now()
        fromTime = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
        toTime = time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, loc)
    }

    var rows []gastoInsumoRow
    if err := db.GDB.Raw(querys.GastosInsumosRango, fromTime, toTime).Scan(&rows).Error; err != nil {
        return nil, "", fmt.Errorf("error al obtener datos: %v", err)
    }
    // Continuar aunque no existan filas; mostraremos resumen del periodo

    // Resumen de compras del periodo (para encabezado)
    var totalCompras int
    var totalBs float64
    if err := db.GDB.Raw(`select coalesce(count(distinct c.id),0) as total_compras,
                                   coalesce(sum(d.cantidad * d.precio_unitario),0) as total_bs
                           from compras_insumos c
                           left join detalle_compras_insumos d on d.id_compra = c.id
                           where c.fecha between ? and ?`, fromTime, toTime).Row().Scan(&totalCompras, &totalBs); err != nil {
        return nil, "", fmt.Errorf("error resumen compras: %v", err)
    }
    var totalItems int
    if err := db.GDB.Raw(`select coalesce(count(d.id),0) as total_items
                           from compras_insumos c
                           left join detalle_compras_insumos d on d.id_compra = c.id
                           where c.fecha between ? and ?`, fromTime, toTime).Row().Scan(&totalItems); err != nil {
        return nil, "", fmt.Errorf("error resumen items: %v", err)
    }
    var topProv []topProveedor
    if err := db.GDB.Raw(`select coalesce(p.nombre,'N/A') as nombre,
                                   coalesce(sum(d.cantidad * d.precio_unitario),0) as total
                           from compras_insumos c
                           left join proveedores p on p.id = c.id_proveedor
                           left join detalle_compras_insumos d on d.id_compra = c.id
                           where c.fecha between ? and ?
                           group by p.nombre
                           order by total desc
                           limit 8`, fromTime, toTime).Scan(&topProv).Error; err != nil {
        return nil, "", fmt.Errorf("error top proveedores: %v", err)
    }
    type mpRow struct{ Metodo string; Cantidad int }
    var mp []mpRow
    // Tolerar esquemas antiguos sin columna metodo_pago: si falla, continuar sin esta sección
    if err := db.GDB.Raw(`select c.metodo_pago as metodo, count(*) as cantidad
                           from compras_insumos c
                           where c.fecha between ? and ?
                           group by c.metodo_pago`, fromTime, toTime).Scan(&mp).Error; err != nil {
        mp = []mpRow{}
    }

    // Separar por tipo de compra
    productos := make([]gastoInsumoRow, 0)
    insumos := make([]gastoInsumoRow, 0)
    for _, r := range rows {
        if r.TipoCompra == "PRODUCTOS" { productos = append(productos, r) } else { insumos = append(insumos, r) }
    }
    var totalCostoProd, totalReventaProd, totalGananciaProd float64
    for _, r := range productos { totalCostoProd += r.CostoTotal; totalReventaProd += r.PrecioTotal; totalGananciaProd += r.Ganancia }
    var totalCostoInsumos float64
    for _, r := range insumos { totalCostoInsumos += r.CostoTotal }

    cfg := config.NewBuilder().
        WithLeftMargin(15).
        WithRightMargin(15).
        WithTopMargin(15).
        WithBottomMargin(15).
        Build()
    m := maroto.New(cfg)

    // Encabezado (alineado a la visual del export PDF)
    m.AddRows(text.NewRow(12, "RESTAURANT DELITTO", props.Text{ Top: 3, Style: fontstyle.Bold, Align: align.Center, Size: 18 }))
    m.AddRow(8, text.NewCol(12, "Gasto por Insumo", props.Text{ Top: 1, Align: align.Center, Style: fontstyle.Bold, Size: 14 }))
    periodo := fmt.Sprintf("Periodo: %s a %s", fromTime.Format("02/01/2006"), toTime.Format("02/01/2006"))
    m.AddRow(8, text.NewCol(12, periodo, props.Text{ Top: 1, Align: align.Center }))
    m.AddRows(line.NewRow(2))

    // Resumen del periodo
    m.AddRow(8,
        text.NewCol(4, fmt.Sprintf("Total compras: %d", totalCompras), props.Text{ Top: 1.0, Align: align.Left, Style: fontstyle.Bold }),
        text.NewCol(4, fmt.Sprintf("Total gastado: Bs %.2f", totalBs), props.Text{ Top: 1.0, Align: align.Center, Style: fontstyle.Bold }),
        text.NewCol(4, fmt.Sprintf("Total items: %d", totalItems), props.Text{ Top: 1.0, Align: align.Right, Style: fontstyle.Bold }),
    )
    if len(topProv) > 0 || len(mp) > 0 {
        m.AddRows(line.NewRow(1))
        m.AddRow(6,
            text.NewCol(6, "Top proveedores", props.Text{ Style: fontstyle.Bold }),
            text.NewCol(6, "Metodos de pago", props.Text{ Style: fontstyle.Bold, Align: align.Right }),
        )
        maxN := len(topProv)
        if len(mp) > maxN { maxN = len(mp) }
        for i := 0; i < maxN; i++ {
            var left, right string
            if i < len(topProv) { left = fmt.Sprintf("%s - Bs %.2f", topProv[i].Nombre, topProv[i].Total) }
            if i < len(mp) { right = fmt.Sprintf("%s: %d", mp[i].Metodo, mp[i].Cantidad) }
            m.AddRow(6,
                text.NewCol(6, left, props.Text{ Top: 0.5, Align: align.Left }),
                text.NewCol(6, right, props.Text{ Top: 0.5, Align: align.Right }),
            )
        }
        m.AddRows(line.NewRow(2))
    }

    // Sección: Compras normales (con reventa)
    if len(productos) > 0 {
        m.AddRow(8, text.NewCol(12, "Compras normales (con reventa)", props.Text{ Style: fontstyle.Bold }))
        m.AddRow(8,
            text.NewCol(4, "Insumo", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(1, "Cantidad", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(2, "P. compra (unit.)", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(2, "Costo total", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(1, "P. reventa", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(1, "Reventa", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(1, "Ganancia", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
        )
        m.AddRows(line.NewRow(1))
        for _, it := range productos {
            m.AddRow(7,
                text.NewCol(4, it.Nombre, props.Text{ Top: 1, Align: align.Left }),
                text.NewCol(1, fmt.Sprintf("%.2f", it.Cantidad), props.Text{ Top: 1, Align: align.Center }),
                text.NewCol(2, fmt.Sprintf("Bs %.2f", it.PrecioCompraUnit), props.Text{ Top: 1, Align: align.Right }),
                text.NewCol(2, fmt.Sprintf("Bs %.2f", it.CostoTotal), props.Text{ Top: 1, Align: align.Right }),
                text.NewCol(1, fmt.Sprintf("Bs %.2f", it.PrecioReventaUnit), props.Text{ Top: 1, Align: align.Right }),
                text.NewCol(1, fmt.Sprintf("Bs %.2f", it.PrecioTotal), props.Text{ Top: 1, Align: align.Right }),
                text.NewCol(1, fmt.Sprintf("Bs %.2f", it.Ganancia), props.Text{ Top: 1, Align: align.Right }),
            )
        }
        m.AddRows(line.NewRow(2))
        m.AddRow(8,
            text.NewCol(6, "TOTALES", props.Text{ Top: 1, Align: align.Right, Style: fontstyle.Bold }),
            text.NewCol(2, fmt.Sprintf("Costo: Bs %.2f", totalCostoProd), props.Text{ Top: 1, Align: align.Right, Style: fontstyle.Bold }),
            text.NewCol(2, fmt.Sprintf("Reventa: Bs %.2f", totalReventaProd), props.Text{ Top: 1, Align: align.Right, Style: fontstyle.Bold }),
            text.NewCol(2, fmt.Sprintf("Ganancia: Bs %.2f", totalGananciaProd), props.Text{ Top: 1, Align: align.Right, Style: fontstyle.Bold }),
        )
    }

    // Sección: Insumos de producción (solo gastos)
    if len(insumos) > 0 {
        m.AddRows(line.NewRow(2))
        m.AddRow(8, text.NewCol(12, "Insumos de producción (solo gastos)", props.Text{ Style: fontstyle.Bold }))
        m.AddRow(8,
            text.NewCol(6, "Insumo", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(2, "Cantidad", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(2, "P. compra (unit.)", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
            text.NewCol(2, "Costo total", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
        )
        m.AddRows(line.NewRow(1))
        for _, it := range insumos {
            m.AddRow(7,
                text.NewCol(6, it.Nombre, props.Text{ Top: 1, Align: align.Left }),
                text.NewCol(2, fmt.Sprintf("%.2f", it.Cantidad), props.Text{ Top: 1, Align: align.Center }),
                text.NewCol(2, fmt.Sprintf("Bs %.2f", it.PrecioCompraUnit), props.Text{ Top: 1, Align: align.Right }),
                text.NewCol(2, fmt.Sprintf("Bs %.2f", it.CostoTotal), props.Text{ Top: 1, Align: align.Right }),
            )
        }
        m.AddRows(line.NewRow(2))
        m.AddRow(8,
            text.NewCol(8, "TOTALES", props.Text{ Top: 1, Align: align.Right, Style: fontstyle.Bold }),
            text.NewCol(4, fmt.Sprintf("Costo: Bs %.2f", totalCostoInsumos), props.Text{ Top: 1, Align: align.Right, Style: fontstyle.Bold }),
        )
    }

    filename := fmt.Sprintf("reporte_gastos_insumos_%s_a_%s.pdf", fromTime.Format("2006-01-02"), toTime.Format("2006-01-02"))
    return m, filename, nil
}





