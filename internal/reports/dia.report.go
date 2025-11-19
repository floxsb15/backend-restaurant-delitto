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

var QueryPedidosDiarios = `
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
	WHERE DATE(p.fecha) = ?
	GROUP BY p.id, p.fecha, p.estado, p.origen, p.metodo_pago, m.nombre
	ORDER BY p.fecha DESC`

var QueryProductoMasVendido = `
	SELECT 
		pr.nombre,
		SUM(dp.cantidad) as total_vendido,
		SUM(dp.subtotal) as total_ganancia
	FROM detalle_pedido dp
	INNER JOIN productos pr ON dp.id_producto = pr.id
	INNER JOIN pedidos p ON dp.id_pedido = p.id
	WHERE DATE(p.fecha) = ? AND p.estado = 'completado'
	GROUP BY pr.id, pr.nombre
	ORDER BY total_vendido DESC
	LIMIT 1`

var QueryEstadisticasDiarias = `
    SELECT 
        COUNT(DISTINCT p.id) as total_pedidos,
        COALESCE(SUM(CASE WHEN p.estado = 'completado' THEN dp.total ELSE 0 END), 0) as ganancia_total,
        SUM(CASE WHEN p.origen = 'caja' THEN 1 ELSE 0 END) as pedidos_caja,
        SUM(CASE WHEN p.origen IN ('cliente','panel-cliente') THEN 1 ELSE 0 END) as pedidos_panel,
        SUM(CASE WHEN p.estado = 'completado' THEN 1 ELSE 0 END) as pedidos_completados
    FROM pedidos p
    LEFT JOIN (
        SELECT id_pedido, SUM(subtotal) AS total
        FROM detalle_pedido
        GROUP BY id_pedido
    ) dp ON dp.id_pedido = p.id
    WHERE DATE(p.fecha) = ?`

type PedidoDiario struct {
	ID         uint      `json:"id"`
	Fecha      time.Time `json:"fecha"`
	Estado     string    `json:"estado"`
	Origen     string    `json:"origen"`
	MetodoPago string    `json:"metodo_pago"`
	MesaNombre string    `json:"mesa_nombre"`
	Total      float64   `json:"total"`
}

type ProductoMasVendido struct {
	Nombre        string  `json:"nombre"`
	TotalVendido  int     `json:"total_vendido"`
	TotalGanancia float64 `json:"total_ganancia"`
}

type EstadisticasDiarias struct {
	TotalPedidos       int     `json:"total_pedidos"`
	GananciaTotal      float64 `json:"ganancia_total"`
	PedidosCaja        int     `json:"pedidos_caja"`
	PedidosPanel       int     `json:"pedidos_panel"`
	PedidosCompletados int     `json:"pedidos_completados"`
}

type MetodoPagoTotalDia struct {
	Metodo string  `json:"metodo"`
	Total  float64 `json:"total"`
}

func ReportePedidosDiarios(w http.ResponseWriter, r *http.Request) {
	// Obtener fecha del query parameter, si no existe usar fecha actual
	fechaStr := r.URL.Query().Get("fecha")
	var fecha time.Time
	var err error

	if fechaStr == "" {
		fecha = time.Now()
	} else {
		fecha, err = time.Parse("2006-01-02", fechaStr)
		if err != nil {
			http.Error(w, "Formato de fecha invalido. Use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
	}

	m, err := makePDFPedidosDiarios(fecha)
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
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"reporte_pedidos_%s.pdf\"", fecha.Format("2006-01-02")))

	if _, err := w.Write(doc.GetBytes()); err != nil {
		http.Error(w, "Error escribiendo PDF en la respuesta", http.StatusInternalServerError)
		return
	}
}

func makePDFPedidosDiarios(fecha time.Time) (core.Maroto, error) {
	fechaStr := fecha.Format("2006-01-02")

	// Obtener estadisticas diarias
	var stats EstadisticasDiarias
	err := db.GDB.Raw(QueryEstadisticasDiarias, fechaStr).Scan(&stats).Error
	if err != nil {
		return nil, fmt.Errorf("error al obtener estadisticas: %v", err)
	}

	// Obtener producto mas vendido
	var productoTop ProductoMasVendido
	err = db.GDB.Raw(QueryProductoMasVendido, fechaStr).Scan(&productoTop).Error
	if err != nil {
		productoTop.Nombre = "Sin ventas"
		productoTop.TotalVendido = 0
	}

	// Totales por método de pago (solo pedidos completados)
	var metodos []MetodoPagoTotalDia
	if err := db.GDB.Raw(`
		SELECT 
			COALESCE(p.metodo_pago, 'N/A') AS metodo,
			COALESCE(SUM(dp.subtotal), 0) AS total
		FROM pedidos p
		LEFT JOIN detalle_pedido dp ON dp.id_pedido = p.id
		WHERE DATE(p.fecha) = ?
		  AND p.estado = 'completado'
		GROUP BY p.metodo_pago
		ORDER BY metodo
	`, fechaStr).Scan(&metodos).Error; err != nil {
		metodos = nil
	}

	// Obtener todos los pedidos del dia
	var pedidos []PedidoDiario
	err = db.GDB.Raw(QueryPedidosDiarios, fechaStr).Scan(&pedidos).Error
	if err != nil {
		return nil, fmt.Errorf("error al obtener pedidos: %v", err)
	}

	cfg := config.NewBuilder().
		WithLeftMargin(15).
		WithRightMargin(15).
		WithTopMargin(15).
		WithBottomMargin(15).
		Build()

	m := maroto.New(cfg)

	// Encabezado
	m.AddRows(text.NewRow(12, "RESTAURANT DELITTO", props.Text{
		Top:   3,
		Style: fontstyle.Bold,
		Align: align.Center,
		Size:  18,
	}))

	m.AddRow(8,
		text.NewCol(12, "REPORTE DIARIO DE PEDIDOS", props.Text{
			Top:   1.0,
			Align: align.Center,
			Style: fontstyle.Bold,
			Size:  14,
		}),
	)

	m.AddRow(8,
		text.NewCol(12, "Fecha: "+fecha.Format("02/01/2006"), props.Text{
			Top:   1.0,
			Align: align.Center,
			Style: fontstyle.Bold,
			Size:  12,
		}),
	)

	m.AddRows(line.NewRow(2))

	// SECCION DE ESTADISTICAS
	m.AddRow(10,
		text.NewCol(12, "RESUMEN DEL DIA", props.Text{
			Top:   1.0,
			Align: align.Left,
			Style: fontstyle.Bold,
			Size:  12,
		}),
	)

	m.AddRows(line.NewRow(1))

	// Estadisticas en 2 filas
	m.AddRow(8,
		text.NewCol(4, "Total de Pedidos:", props.Text{
			Top:   1.0,
			Align: align.Left,
			Style: fontstyle.Bold,
		}),
		text.NewCol(2, fmt.Sprintf("%d", stats.TotalPedidos), props.Text{
			Top:   1.0,
			Align: align.Left,
		}),
		text.NewCol(4, "", props.Text{}),
		text.NewCol(2, "", props.Text{}),
	)

	m.AddRow(8,
		text.NewCol(4, "Pedidos desde Caja:", props.Text{
			Top:   1.0,
			Align: align.Left,
			Style: fontstyle.Bold,
		}),
		text.NewCol(2, fmt.Sprintf("%d", stats.PedidosCaja), props.Text{
			Top:   1.0,
			Align: align.Left,
		}),
		text.NewCol(4, "Pedidos Panel Cliente:", props.Text{
			Top:   1.0,
			Align: align.Left,
			Style: fontstyle.Bold,
		}),
		text.NewCol(2, fmt.Sprintf("%d", stats.PedidosPanel), props.Text{
			Top:   1.0,
			Align: align.Left,
		}),
	)

	// Fila adicional: Pedidos Completados
	m.AddRow(6,
		text.NewCol(4, "Pedidos Completados:", props.Text{
			Top:   1.0,
			Align: align.Left,
			Style: fontstyle.Bold,
		}),
		text.NewCol(2, fmt.Sprintf("%d", stats.PedidosCompletados), props.Text{
			Top:   1.0,
			Align: align.Left,
		}),
	)

	m.AddRows(line.NewRow(1))

	// Totales por método de pago
	if len(metodos) > 0 {
		var totalMetodos float64
		for _, mt := range metodos {
			totalMetodos += mt.Total
		}

		m.AddRow(8,
			text.NewCol(12, "TOTALES POR MÉTODO DE PAGO", props.Text{
				Top:   1.0,
				Align: align.Left,
				Style: fontstyle.Bold,
				Size:  12,
			}),
		)

		m.AddRows(line.NewRow(1))

		m.AddRow(8,
			text.NewCol(6, "Método", props.Text{
				Style: fontstyle.Bold,
				Align: align.Left,
			}),
			text.NewCol(6, "Total (Bs)", props.Text{
				Style: fontstyle.Bold,
				Align: align.Right,
			}),
		)

		m.AddRows(line.NewRow(1))

		for _, mt := range metodos {
			m.AddRow(7,
				text.NewCol(6, mt.Metodo, props.Text{
					Top:   1.0,
					Align: align.Left,
				}),
				text.NewCol(6, fmt.Sprintf("Bs %.2f", mt.Total), props.Text{
					Top:   1.0,
					Align: align.Right,
				}),
			)
		}

		m.AddRows(line.NewRow(1))

		m.AddRow(7,
			text.NewCol(6, "TOTAL MÉTODOS", props.Text{
				Top:   1.0,
				Align: align.Left,
				Style: fontstyle.Bold,
			}),
			text.NewCol(6, fmt.Sprintf("Bs %.2f", totalMetodos), props.Text{
				Top:   1.0,
				Align: align.Right,
				Style: fontstyle.Bold,
			}),
		)

		m.AddRows(line.NewRow(2))
	}

	// Producto mas vendido
	m.AddRow(8,
		text.NewCol(4, "Producto Mas Vendido:", props.Text{
			Top:   1.0,
			Align: align.Left,
			Style: fontstyle.Bold,
		}),
		text.NewCol(8, productoTop.Nombre, props.Text{
			Top:   1.0,
			Align: align.Left,
		}),
	)

	if productoTop.TotalVendido > 0 {
		m.AddRow(6,
			text.NewCol(4, "", props.Text{}),
			text.NewCol(8, fmt.Sprintf("Cantidad vendida: %d unidades",
				productoTop.TotalVendido), props.Text{
				Top:   1.0,
				Align: align.Left,
				Size:  9,
			}),
		)
	}

	m.AddRows(line.NewRow(2))

	// SECCION DE PEDIDOS DETALLADOS
	if len(pedidos) > 0 {
		m.AddRow(10,
			text.NewCol(12, "DETALLE DE PEDIDOS", props.Text{
				Top:   1.0,
				Align: align.Left,
				Style: fontstyle.Bold,
				Size:  12,
			}),
		)

		m.AddRows(line.NewRow(1))

		// Encabezado de tabla
		m.AddRow(8,
			text.NewCol(1, "#", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(1, "ID", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(2, "HORA", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(2, "MESA", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(2, "ORIGEN", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(2, "METODO", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(1, "ESTADO", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(1, "TOTAL", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
		)

		m.AddRows(line.NewRow(1))

		// Listado de pedidos
		var totalGanancia float64
		for _, pedido := range pedidos {
			totalGanancia += pedido.Total
		}

		for i, pedido := range pedidos {
			hora := pedido.Fecha.Format("15:04:05")

			m.AddRow(7,
				text.NewCol(1, fmt.Sprintf("%d", i+1), props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(1, fmt.Sprintf("%d", pedido.ID), props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(2, hora, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(2, pedido.MesaNombre, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(2, pedido.Origen, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(2, pedido.MetodoPago, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(1, pedido.Estado, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(1, fmt.Sprintf("%.2f", pedido.Total), props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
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
	} else {
		m.AddRow(10,
			text.NewCol(12, "No se registraron pedidos en esta fecha", props.Text{
				Top:   1.0,
				Align: align.Center,
				Style: fontstyle.Bold,
			}),
		)
	}

	m.AddRows(line.NewRow(2))

	// Pie de pagina
	horaGeneracion := time.Now().Format("15:04:05")
	m.AddRow(6,
		text.NewCol(12, fmt.Sprintf("Reporte generado el %s a las %s",
			time.Now().Format("02/01/2006"), horaGeneracion), props.Text{
			Top:   1.0,
			Align: align.Center,
			Size:  8,
		}),
	)

	return m, nil
}
