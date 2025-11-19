package reports

import (
	"backend-restaurant-delitto/internal/db"
	"fmt"
	"net/http"
	"strings"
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

var QueryInsumos = `
	SELECT 
		i.nombre,
		i.stock_actual,
		i.stock_minimo,
		i.unidad_medida,
		i.tipo_compra,
		COALESCE(ci.nombre, 'Sin Categoria') as categoria,
		COALESCE(p.nombre, 'Sin Proveedor') as proveedor
	FROM insumos i
	LEFT JOIN categoria_insumo ci ON i.id_categoria = ci.id
	LEFT JOIN proveedores p ON i.id_proveedor = p.id
	ORDER BY i.tipo_compra, ci.nombre, i.nombre
`

type InsumoReporte struct {
	Nombre       string  `json:"nombre"`
	StockActual  float64 `json:"stock_actual"`
	StockMinimo  float64 `json:"stock_minimo"`
	UnidadMedida string  `json:"unidad_medida"`
	TipoCompra   string  `json:"tipo_compra"`
	Categoria    string  `json:"categoria"`
	Proveedor    string  `json:"proveedor"`
}

// ReporteInsumos genera un PDF de insumos y productos.
// Parámetro opcional ?tipo_compra=INSUMOS|PRODUCTOS para filtrar.
func ReporteInsumos(w http.ResponseWriter, r *http.Request) {
	tipoParam := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("tipo_compra")))

	m, err := makePDFInsumos(tipoParam)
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
	w.Header().Set("Content-Disposition", "attachment; filename=\"reporte_insumos.pdf\"")

	if _, err := w.Write(doc.GetBytes()); err != nil {
		http.Error(w, "Error escribiendo PDF en la respuesta", http.StatusInternalServerError)
		return
	}
}

func makePDFInsumos(tipoCompra string) (core.Maroto, error) {
	var insumos []InsumoReporte
	if err := db.GDB.Raw(QueryInsumos).Scan(&insumos).Error; err != nil {
		return nil, fmt.Errorf("error al obtener insumos: %v", err)
	}

	tipoCompra = strings.ToUpper(strings.TrimSpace(tipoCompra))
	if tipoCompra != "" {
		var filtrados []InsumoReporte
		for _, in := range insumos {
			if strings.ToUpper(strings.TrimSpace(in.TipoCompra)) == tipoCompra {
				filtrados = append(filtrados, in)
			}
		}
		insumos = filtrados
	}

	if len(insumos) == 0 {
		return nil, fmt.Errorf("no se encontraron insumos")
	}

	cfg := config.NewBuilder().
		WithLeftMargin(15).
		WithRightMargin(15).
		WithTopMargin(15).
		WithBottomMargin(15).
		Build()

	m := maroto.New(cfg)

	// Encabezado principal
	m.AddRows(text.NewRow(12, "RESTAURANT DELITTO", props.Text{
		Top:   3,
		Style: fontstyle.Bold,
		Align: align.Center,
		Size:  18,
	}))

	titulo := "REPORTE DE INSUMOS Y PRODUCTOS"
	if tipoCompra == "INSUMOS" {
		titulo = "REPORTE DE INSUMOS"
	} else if tipoCompra == "PRODUCTOS" {
		titulo = "REPORTE DE PRODUCTOS"
	}

	m.AddRow(8,
		text.NewCol(12, titulo, props.Text{
			Top:   1.0,
			Align: align.Center,
			Style: fontstyle.Bold,
			Size:  14,
		}),
	)

	fechaActual := time.Now().Format("02/01/2006 15:04:05")
	m.AddRow(8,
		text.NewCol(12, "Fecha de generacion: "+fechaActual, props.Text{
			Top:   1.0,
			Align: align.Center,
		}),
	)

	m.AddRows(line.NewRow(2))

	// Encabezado de tabla
	if tipoCompra == "INSUMOS" {
		// Solo insumos de producción: sin columnas de stock
		m.AddRow(8,
			text.NewCol(4, "NOMBRE", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(2, "UNIDAD", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(3, "CATEGORIA", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(3, "PROVEEDOR", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
		)
	} else {
		// Combinado o solo productos: incluye stock
		m.AddRow(8,
			text.NewCol(3, "NOMBRE", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(2, "STOCK ACTUAL", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(2, "STOCK MINIMO", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(2, "CATEGORIA", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
			text.NewCol(3, "PROVEEDOR", props.Text{
				Style: fontstyle.Bold,
				Align: align.Center,
			}),
		)
	}

	m.AddRows(line.NewRow(1))

	// Listado, agrupado por tipo de compra y categoría
	tipoCompraActual := ""
	categoriaActual := ""
	insumosAlerta := 0

	for _, insumo := range insumos {
		// Separador por tipo de compra
		if tipoCompraActual != insumo.TipoCompra {
			if tipoCompraActual != "" {
				m.AddRows(line.NewRow(2))
			}
			tipoCompraActual = insumo.TipoCompra
			categoriaActual = ""

			m.AddRow(7,
				text.NewCol(12, "Tipo de compra: "+insumo.TipoCompra, props.Text{
					Top:   1.0,
					Align: align.Left,
					Style: fontstyle.Bold,
				}),
			)

			m.AddRows(line.NewRow(1))
		}

		// Separador por categoría
		if categoriaActual != insumo.Categoria {
			if categoriaActual != "" {
				m.AddRows(line.NewRow(1))
			}
			categoriaActual = insumo.Categoria
		}

		if tipoCompra == "INSUMOS" {
			// Sin columnas de stock
			m.AddRow(7,
				text.NewCol(4, insumo.Nombre, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(2, insumo.UnidadMedida, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(3, insumo.Categoria, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(3, insumo.Proveedor, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
			)
		} else {
			// Con stock y unidad de medida al lado del valor
			enAlerta := insumo.StockActual <= insumo.StockMinimo
			if enAlerta {
				insumosAlerta++
			}

			stockActual := fmt.Sprintf("%.2f %s", insumo.StockActual, insumo.UnidadMedida)
			stockMinimo := fmt.Sprintf("%.2f %s", insumo.StockMinimo, insumo.UnidadMedida)

			nombre := insumo.Nombre
			if enAlerta {
				nombre = "*** " + nombre
			}

			m.AddRow(7,
				text.NewCol(3, nombre, props.Text{
					Top:   1.0,
					Align: align.Center,
					Style: func() fontstyle.Type {
						if enAlerta {
							return fontstyle.Bold
						}
						return fontstyle.Normal
					}(),
				}),
				text.NewCol(2, stockActual, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(2, stockMinimo, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(2, insumo.Categoria, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
				text.NewCol(3, insumo.Proveedor, props.Text{
					Top:   1.0,
					Align: align.Center,
				}),
			)
		}
	}

	m.AddRows(line.NewRow(2))

	// Resumen final
	if tipoCompra == "INSUMOS" {
		m.AddRow(8,
			text.NewCol(12, fmt.Sprintf("Total de insumos: %d", len(insumos)), props.Text{
				Top:   1.0,
				Align: align.Right,
				Style: fontstyle.Bold,
			}),
		)
	} else {
		m.AddRow(8,
			text.NewCol(6, fmt.Sprintf("Total de insumos: %d", len(insumos)), props.Text{
				Top:   1.0,
				Align: align.Left,
				Style: fontstyle.Bold,
			}),
			text.NewCol(6, fmt.Sprintf("Insumos en alerta: %d", insumosAlerta), props.Text{
				Top:   1.0,
				Align: align.Right,
				Style: fontstyle.Bold,
			}),
		)

		if insumosAlerta > 0 {
			m.AddRow(6,
				text.NewCol(12, "Los insumos en negritas indican insumos con stock actual igual o menor al stock minimo", props.Text{
					Top:   1.0,
					Align: align.Center,
					Size:  8,
				}),
			)
		}
	}

	return m, nil
}

