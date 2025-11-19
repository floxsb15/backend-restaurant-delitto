package reports

import (
	"backend-restaurant-delitto/internal/db"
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

var QueryPedidosRango = `
    SELECT 
        p.id,
        p.fecha,
        p.estado,
        p.origen,
        p.metodo_pago,
        CASE WHEN p.id_mesa IS NULL THEN 'Para llevar' ELSE COALESCE(m.nombre, 'Sin Mesa') END as mesa_nombre,
        COALESCE(SUM(CASE WHEN p.estado = 'completado' THEN dp.subtotal ELSE 0 END), 0) as total
    FROM pedidos p
    LEFT JOIN mesas m ON p.id_mesa = m.id
    LEFT JOIN detalle_pedido dp ON p.id = dp.id_pedido
    WHERE DATE(p.fecha) BETWEEN ? AND ?
    GROUP BY p.id, p.fecha, p.estado, p.origen, p.metodo_pago, m.nombre
    ORDER BY p.fecha DESC`

var QueryProductoMasVendidoRango = `
    SELECT 
        pr.nombre,
        SUM(dp.cantidad) as total_vendido,
        SUM(dp.subtotal) as total_ganancia
    FROM detalle_pedido dp
    INNER JOIN productos pr ON dp.id_producto = pr.id
    INNER JOIN pedidos p ON dp.id_pedido = p.id
    WHERE DATE(p.fecha) BETWEEN ? AND ? AND p.estado = 'completado'
    GROUP BY pr.id, pr.nombre
    ORDER BY total_vendido DESC
    LIMIT 1`

var QueryEstadisticasRango = `
    SELECT 
        COUNT(DISTINCT p.id) as total_pedidos,
        COALESCE(SUM(CASE WHEN p.estado = 'completado' THEN dp.subtotal ELSE 0 END), 0) as ganancia_total,
        SUM(CASE WHEN p.origen = 'caja' THEN 1 ELSE 0 END) as pedidos_caja,
        SUM(CASE WHEN p.origen IN ('cliente','panel-cliente') THEN 1 ELSE 0 END) as pedidos_panel,
        SUM(CASE WHEN p.estado = 'completado' THEN 1 ELSE 0 END) as pedidos_completados
    FROM pedidos p
    LEFT JOIN detalle_pedido dp ON p.id = dp.id_pedido
    WHERE DATE(p.fecha) BETWEEN ? AND ?`

type PedidoRango struct {
	ID         uint      `json:"id"`
	Fecha      time.Time `json:"fecha"`
	Estado     string    `json:"estado"`
	Origen     string    `json:"origen"`
	MetodoPago string    `json:"metodo_pago"`
	MesaNombre string    `json:"mesa_nombre"`
	Total      float64   `json:"total"`
}

type ProductoMasVendidoRango struct {
	Nombre        string  `json:"nombre"`
	TotalVendido  int     `json:"total_vendido"`
	TotalGanancia float64 `json:"total_ganancia"`
}

type EstadisticasRango struct {
	TotalPedidos       int     `json:"total_pedidos"`
	GananciaTotal      float64 `json:"ganancia_total"`
	PedidosCaja        int     `json:"pedidos_caja"`
	PedidosPanel       int     `json:"pedidos_panel"`
	PedidosCompletados int     `json:"pedidos_completados"`
}

type MetodoPagoTotal struct {
	Metodo string  `json:"metodo"`
	Total  float64 `json:"total"`
}

func ReportePedidosRango(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from := q.Get("from")
	to := q.Get("to")

	layout := "2006-01-02"
	if from == "" || to == "" {
		today := time.Now().Format(layout)
		if from == "" {
			from = today
		}
		if to == "" {
			to = today
		}
	}

	// Validar formato
	if _, err := time.Parse(layout, from); err != nil {
		http.Error(w, "from invalido", http.StatusBadRequest)
		return
	}
	if _, err := time.Parse(layout, to); err != nil {
		http.Error(w, "to invalido", http.StatusBadRequest)
		return
	}

	m, filename, err := makePDFPedidosRango(from, to)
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

func makePDFPedidosRango(from, to string) (core.Maroto, string, error) {
	// Datos
	var stats EstadisticasRango
	if err := db.GDB.Raw(QueryEstadisticasRango, from, to).Scan(&stats).Error; err != nil {
		return nil, "", fmt.Errorf("error al obtener estadÃ­sticas: %v", err)
	}
	var top ProductoMasVendidoRango
	_ = db.GDB.Raw(QueryProductoMasVendidoRango, from, to).Scan(&top).Error
	var pedidos []PedidoRango
	if err := db.GDB.Raw(QueryPedidosRango, from, to).Scan(&pedidos).Error; err != nil {
		return nil, "", fmt.Errorf("error al obtener pedidos: %v", err)
	}

	// Totales por método de pago (solo pedidos completados)
	var metodos []MetodoPagoTotal
	if err := db.GDB.Raw(`
        SELECT 
            COALESCE(p.metodo_pago, 'N/A') AS metodo,
            COALESCE(SUM(dp.subtotal), 0) AS total
        FROM pedidos p
        LEFT JOIN detalle_pedido dp ON dp.id_pedido = p.id
        WHERE DATE(p.fecha) BETWEEN ? AND ?
          AND p.estado = 'completado'
        GROUP BY p.metodo_pago
        ORDER BY metodo
    `, from, to).Scan(&metodos).Error; err != nil {
		metodos = nil
	}

	cfg := config.NewBuilder().
		WithLeftMargin(15).
		WithRightMargin(15).
		WithTopMargin(15).
		WithBottomMargin(15).
		Build()
	m := maroto.New(cfg)

	// Encabezado
	m.AddRows(text.NewRow(12, "RESTAURANT DELITTO", props.Text{Top: 3, Style: fontstyle.Bold, Align: align.Center, Size: 18}))
	m.AddRow(8, text.NewCol(12, "REPORTE DE PEDIDOS (RANGO)", props.Text{Top: 1, Align: align.Center, Style: fontstyle.Bold, Size: 14}))
	m.AddRow(8, text.NewCol(12, fmt.Sprintf("Periodo: %s a %s", toHuman(from), toHuman(to)), props.Text{Top: 1, Align: align.Center, Style: fontstyle.Bold}))
	m.AddRows(line.NewRow(2))

	// Resumen
	m.AddRow(8, text.NewCol(12, "RESUMEN", props.Text{Style: fontstyle.Bold}))
	m.AddRows(line.NewRow(1))
	m.AddRow(8,
		text.NewCol(4, "Total de Pedidos:", props.Text{}), text.NewCol(2, fmt.Sprintf("%d", stats.TotalPedidos), props.Text{Align: align.Right}),
		text.NewCol(4, "", props.Text{}), text.NewCol(2, "", props.Text{}),
	)
	m.AddRow(8,
		text.NewCol(4, "Pedidos Caja:", props.Text{}), text.NewCol(2, fmt.Sprintf("%d", stats.PedidosCaja), props.Text{Align: align.Right}),
		text.NewCol(4, "Pedidos Panel:", props.Text{}), text.NewCol(2, fmt.Sprintf("%d", stats.PedidosPanel), props.Text{Align: align.Right}),
	)
	m.AddRow(8,
		text.NewCol(4, "Completados:", props.Text{}), text.NewCol(2, fmt.Sprintf("%d", stats.PedidosCompletados), props.Text{Align: align.Right}),
		text.NewCol(4, "Top Producto:", props.Text{}), text.NewCol(2, fmt.Sprintf("%s", top.Nombre), props.Text{Align: align.Right}),
	)
	if top.TotalVendido > 0 {
		m.AddRow(6,
			text.NewCol(12, fmt.Sprintf("Cantidad vendida: %d unidades", top.TotalVendido), props.Text{Align: align.Right, Size: 9}),
		)
	}
	m.AddRows(line.NewRow(2))

	// Totales por método de pago
	if len(metodos) > 0 {
		var totalMetodos float64
		for _, mt := range metodos {
			totalMetodos += mt.Total
		}

		m.AddRow(8, text.NewCol(12, "TOTALES POR MÉTODO DE PAGO", props.Text{Style: fontstyle.Bold}))
		m.AddRows(line.NewRow(1))
		m.AddRow(8,
			text.NewCol(6, "Método", props.Text{Style: fontstyle.Bold, Align: align.Left}),
			text.NewCol(6, "Total (Bs)", props.Text{Style: fontstyle.Bold, Align: align.Right}),
		)
		m.AddRows(line.NewRow(1))
		for _, mt := range metodos {
			m.AddRow(7,
				text.NewCol(6, mt.Metodo, props.Text{Align: align.Left}),
				text.NewCol(6, fmt.Sprintf("Bs %.2f", mt.Total), props.Text{Align: align.Right}),
			)
		}
		m.AddRows(line.NewRow(1))
		m.AddRow(7,
			text.NewCol(6, "TOTAL MÉTODOS", props.Text{Style: fontstyle.Bold, Align: align.Left}),
			text.NewCol(6, fmt.Sprintf("Bs %.2f", totalMetodos), props.Text{Style: fontstyle.Bold, Align: align.Right}),
		)
		m.AddRows(line.NewRow(2))
	}

	// Lista de pedidos
	m.AddRow(8, text.NewCol(12, "DETALLE DE PEDIDOS", props.Text{Style: fontstyle.Bold}))
	m.AddRows(line.NewRow(1))
	m.AddRow(8,
		text.NewCol(1, "#", props.Text{Style: fontstyle.Bold, Align: align.Center}),
		text.NewCol(2, "ID", props.Text{Style: fontstyle.Bold, Align: align.Center}),
		text.NewCol(3, "Fecha", props.Text{Style: fontstyle.Bold, Align: align.Center}),
		text.NewCol(2, "Origen", props.Text{Style: fontstyle.Bold, Align: align.Center}),
		text.NewCol(2, "Método", props.Text{Style: fontstyle.Bold, Align: align.Center}),
		text.NewCol(1, "Estado", props.Text{Style: fontstyle.Bold, Align: align.Center}),
		text.NewCol(1, "Total", props.Text{Style: fontstyle.Bold, Align: align.Center}),
	)
	m.AddRows(line.NewRow(1))
	var totalGanancia float64
	for _, p := range pedidos {
		totalGanancia += p.Total
	}

	for i, p := range pedidos {
		m.AddRow(7,
			text.NewCol(1, fmt.Sprintf("%d", i+1), props.Text{Align: align.Center}),
			text.NewCol(2, fmt.Sprintf("%d", p.ID), props.Text{Align: align.Center}),
			text.NewCol(3, p.Fecha.Format("02/01/2006 15:04"), props.Text{Align: align.Center}),
			text.NewCol(2, p.Origen, props.Text{Align: align.Center}),
			text.NewCol(2, p.MetodoPago, props.Text{Align: align.Center}),
			text.NewCol(1, p.Estado, props.Text{Align: align.Center}),
			text.NewCol(1, fmt.Sprintf("Bs %.2f", p.Total), props.Text{Align: align.Right}),
		)
	}

	// Ganancia total al final del reporte
	m.AddRows(line.NewRow(2))
	m.AddRow(8,
		text.NewCol(8, "GANANCIA TOTAL (pedidos completados):", props.Text{
			Top:   1.0,
			Align: align.Right,
			Style: fontstyle.Bold,
		}),
		text.NewCol(4, fmt.Sprintf("Bs %.2f", totalGanancia), props.Text{
			Top:   1.0,
			Align: align.Right,
			Style: fontstyle.Bold,
		}),
	)

	filename := fmt.Sprintf("reporte_pedidos_%s_a_%s.pdf", from, to)
	return m, filename, nil
}

func toHuman(ymd string) string {
	t, err := time.Parse("2006-01-02", ymd)
	if err != nil {
		return ymd
	}
	return t.Format("02/01/2006")
}
