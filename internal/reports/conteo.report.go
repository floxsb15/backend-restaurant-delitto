package reports

import (
    "encoding/json"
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

type ConteoItem struct {
    IDInsumo     uint    `json:"id_insumo"`
    Nombre       string  `json:"nombre"`
    UnidadMedida string  `json:"unidad_medida"`
    StockSistema float64 `json:"stock_sistema"`
    StockContado float64 `json:"stock_contado"`
    Diferencia   float64 `json:"diferencia"`
}

type ConteoPayload struct {
    Fecha   string       `json:"fecha"`
    Usuario string       `json:"usuario"`
    Tipo    string       `json:"tipo"` // INSUMOS | PRODUCTOS
    Items   []ConteoItem `json:"items"`
}

func ReporteConteo(w http.ResponseWriter, r *http.Request) {
    var payload ConteoPayload
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        http.Error(w, "payload inválido: "+err.Error(), http.StatusBadRequest)
        return
    }
    if len(payload.Items) == 0 {
        http.Error(w, "no hay items de conteo", http.StatusBadRequest)
        return
    }

    m, err := makePDFConteo(payload)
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
    w.Header().Set("Content-Disposition", "attachment; filename=\"reporte_conteo.pdf\"")
    if _, err := w.Write(doc.GetBytes()); err != nil {
        http.Error(w, "Error escribiendo PDF en la respuesta", http.StatusInternalServerError)
        return
    }
}

func makePDFConteo(p ConteoPayload) (core.Maroto, error) {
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
        text.NewCol(12, "REPORTE DE CONTEO SEMANAL", props.Text{
            Top:   1.0,
            Align: align.Center,
            Style: fontstyle.Bold,
            Size:  14,
        }),
    )

    fechaTexto := p.Fecha
    if fechaTexto == "" {
        fechaTexto = time.Now().Format("02/01/2006 15:04:05")
    }

    // Metadatos
    m.AddRow(6,
        text.NewCol(6, fmt.Sprintf("Fecha: %s", fechaTexto), props.Text{ Align: align.Left }),
        text.NewCol(6, fmt.Sprintf("Usuario: %s", p.Usuario), props.Text{ Align: align.Right }),
    )
    m.AddRow(6,
        text.NewCol(12, fmt.Sprintf("Tipo: %s", p.Tipo), props.Text{ Align: align.Center }),
    )

    m.AddRows(line.NewRow(2))

    // Encabezado de tabla
    m.AddRow(8,
        text.NewCol(5, "NOMBRE", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
        text.NewCol(2, "SISTEMA", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
        text.NewCol(2, "CONTADO", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
        text.NewCol(3, "DIFERENCIA", props.Text{ Style: fontstyle.Bold, Align: align.Center }),
    )
    m.AddRows(line.NewRow(1))

    var totalDif float64
    for _, it := range p.Items {
        totalDif += it.Diferencia
        m.AddRow(7,
            text.NewCol(5, it.Nombre, props.Text{ Align: align.Left }),
            text.NewCol(2, fmt.Sprintf("%.3f", it.StockSistema), props.Text{ Align: align.Center }),
            text.NewCol(2, fmt.Sprintf("%.3f", it.StockContado), props.Text{ Align: align.Center }),
            text.NewCol(3, fmt.Sprintf("%.3f", it.Diferencia), props.Text{ Align: align.Center }),
        )
    }

    m.AddRows(line.NewRow(2))

    // Resumen
    m.AddRow(8,
        text.NewCol(6, fmt.Sprintf("Items ajustados: %d", len(p.Items)), props.Text{ Align: align.Left, Style: fontstyle.Bold }),
        text.NewCol(6, fmt.Sprintf("Diferencia total: %.3f", totalDif), props.Text{ Align: align.Right, Style: fontstyle.Bold }),
    )

    return m, nil
}

