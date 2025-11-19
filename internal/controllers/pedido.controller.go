package controllers

import (
    "backend-restaurant-delitto/internal/db"
    "backend-restaurant-delitto/internal/models"
    "backend-restaurant-delitto/internal/querys"
    "encoding/json"
    "net/http"
    "time"
    "fmt"
    "strings"
    "os"

    "github.com/gorilla/mux"
    "gorm.io/datatypes"
    "gorm.io/gorm"
)

type Productos struct {
	ID       uint    `json:"id"`
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Cantidad uint    `json:"cantidad"`
}

type PedidoEntrante struct {
    Origen        string                          `json:"origen"`
    Comentario    string                          `json:"comentario"`
    Productos     datatypes.JSONType[[]Productos] `json:"productos"`
    IDMesa        uint                            `json:"id_mesa"`
    IDCliente     *uint                           `json:"id_cliente"`
    MontoRecibido float64                         `json:"monto_recibido"`
    MetodoPago    string                          `json:"metodo_pago"`
    Cambio        float64                         `json:"cambio"`
    ParaLlevar    bool                            `json:"para_llevar"`
}

func RegistrarPedido(w http.ResponseWriter, r *http.Request) {
	var pedidoEntrante PedidoEntrante

	if err := json.NewDecoder(r.Body).Decode(&pedidoEntrante); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var estado string
	if pedidoEntrante.Origen == "caja" {
		estado = "completado"
	} else if pedidoEntrante.Origen == "cliente" {
		estado = "pendiente"
	} else {
		estado = "pendiente" // Default status
	}

    var idMesaPtr *uint
    if !pedidoEntrante.ParaLlevar && pedidoEntrante.IDMesa > 0 {
        id := pedidoEntrante.IDMesa
        idMesaPtr = &id
    }
    // Obtener productos del pedido
    var productosEntrada []Productos
    productosEntrada = pedidoEntrante.Productos.Data()
    // Verificar cupo diario para productos sin stock vinculado
    if err := verificarCupoDiarioParaPedido(db.GDB, productosEntrada); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    // Verificar stock disponible para productos comerciales vinculados a insumos
    if err := verificarStockComercialParaPedido(db.GDB, productosEntrada); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    var nuevo_pedido = models.Pedido{
        Estado:        estado,
        Fecha:         time.Now(),
        Origen:        pedidoEntrante.Origen,
        Comentario:    pedidoEntrante.Comentario,
        IDMesa:        idMesaPtr,
        IDCliente:     func() *uint { if pedidoEntrante.IDCliente!=nil && *pedidoEntrante.IDCliente>0 { return pedidoEntrante.IDCliente }; return nil }(),
        MontoRecibido: pedidoEntrante.MontoRecibido,
        MetodoPago:    pedidoEntrante.MetodoPago,
        Cambio:        pedidoEntrante.Cambio,
    }

    tx := db.GDB.Begin()
	if err := tx.Create(&nuevo_pedido).Error; err != nil {
		tx.Rollback()
		http.Error(w, "Error al registrar pedido", http.StatusInternalServerError)
		return
	}
    // productosEntrada ya cargado arriba
    var totalPedido float64 = 0
    for _, producto := range productosEntrada {
            sub := producto.Precio * float64(producto.Cantidad)
            totalPedido += sub
            if err := tx.Create(&models.DetallePedido{
                IDProducto: producto.ID,
                SubTotal:   sub,
                Cantidad:   producto.Cantidad,
                IDPedido:   nuevo_pedido.ID,
            }).Error; err != nil {
                tx.Rollback()
                http.Error(w, "Error en relacion Pedido - Producto", http.StatusInternalServerError)
                return
            }
        }
    // VinculaciÃ³n con insumos deshabilitada: no verificar ni descontar stock cuando nace completado
    if nuevo_pedido.Estado == "completado" {
        // No-op
    }
    // Si no es para llevar y se especificÃ³ mesa, marcar como ocupada
    if !pedidoEntrante.ParaLlevar && pedidoEntrante.IDMesa > 0 {
        var mesa models.Mesa
        if err := tx.Where("id = ?", pedidoEntrante.IDMesa).First(&mesa).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Mesa no encontrada", http.StatusNotFound)
            return
        }
        mesa.Estado = "Ocupado"
        if err := tx.Save(&mesa).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Error al actualizar estado de la mesa", http.StatusInternalServerError)
            return
        }
    }
    tx.Commit()
    // Si el pedido naciÃ³ completado, descontar stock de productos comerciales (post-commit)
    if nuevo_pedido.Estado == "completado" {
        if err := descontarStockComercialPorPedido(db.GDB, nuevo_pedido.ID); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
    }

    // Notificar a cajeros: nuevo pedido de cliente pendiente
    if strings.ToLower(nuevo_pedido.Origen) == "cliente" && strings.ToLower(nuevo_pedido.Estado) != "completado" {
        broadcastNewOrder(orderEvent{
            ID:         nuevo_pedido.ID,
            Estado:     nuevo_pedido.Estado,
            Origen:     nuevo_pedido.Origen,
            Fecha:      time.Now().Format(time.RFC3339),
            IDMesa:     func() uint { if nuevo_pedido.IDMesa!=nil { return *nuevo_pedido.IDMesa }; return uint(0)}(),
            Total:      totalPedido,
            MetodoPago: nuevo_pedido.MetodoPago,
            Comentario: nuevo_pedido.Comentario,
        })
    }

    // Notificar nuevo pedido pendiente (origen cliente) via SSE
    if strings.ToLower(nuevo_pedido.Origen) == "cliente" && strings.ToLower(nuevo_pedido.Estado) != "completado" {
        broadcastNewOrder(orderEvent{
            ID:     nuevo_pedido.ID,
            Estado: nuevo_pedido.Estado,
            Origen: nuevo_pedido.Origen,
            Fecha:  time.Now().Format(time.RFC3339),
        })
    }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(nuevo_pedido)
}

type PedidoJSON struct {
    ID        uint            `json:"id"`
    Fecha     string          `json:"fecha"`
    Estado    string          `json:"estado"`
    Origen    string          `json:"origen"`
    MetodoPago string		`json:"metodo_pago"`
    MontoRecibido float64     `json:"monto_recibido"`
    Cambio        float64     `json:"cambio"`
    Productos json.RawMessage `json:"productos"`
}

func ObtenerPedidos(w http.ResponseWriter, r *http.Request) {
	var pedidos []PedidoJSON

	err := db.GDB.Raw(querys.PedidosJSONB).Scan(&pedidos).Error
	if err != nil {
		http.Error(w, "Error en la consulta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pedidos)
}

// ObtenerPedidosRango devuelve pedidos entre fechas (YYYY-MM-DD)
func ObtenerPedidosRango(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    from := q.Get("from")
    to := q.Get("to")

    layout := "2006-01-02"
    // Defaults: Ãºltimos 7 dÃ­as (incluye hoy)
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

    var pedidos []PedidoJSON
    if err := db.GDB.Raw(querys.PedidosJSONBRango, from, to).Scan(&pedidos).Error; err != nil {
        http.Error(w, "Error en la consulta", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(pedidos)
}

type EstadoPedido struct {
    Estado        string  `json:"estado"`
    MontoRecibido float64 `json:"monto_recibido"`
    Cambio        float64 `json:"cambio"`
}

func ModificarEstadoPedido(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var estadoPedido EstadoPedido

	if err := json.NewDecoder(r.Body).Decode(&estadoPedido); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

    var pedido models.Pedido
    if err := db.GDB.First(&pedido, id).Error; err != nil {
        http.Error(w, "Pedido no encontrado", http.StatusNotFound)
        return
    }

    pedido.Estado = estadoPedido.Estado
    // Actualizar monto recibido y cambio si vienen en la peticiÃ³n (al cerrar pedido de cliente)
    if estadoPedido.MontoRecibido != 0 || estadoPedido.Cambio != 0 {
        pedido.MontoRecibido = estadoPedido.MontoRecibido
        pedido.Cambio = estadoPedido.Cambio
    }
    // Si se marcÃ³ como completado, verificar y descontar stock, y guardar estado dentro de la transacciÃ³n
    if pedido.Estado == "completado" {
        tx := db.GDB.Begin()
        // Descontar stock de productos comerciales al completar
        if err := descontarStockComercialPorPedido(tx, pedido.ID); err != nil {
            tx.Rollback()
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        // VinculaciÃ³n con insumos deshabilitada: omitir verificaciÃ³n de stock
        // VinculaciÃ³n con insumos deshabilitada: omitir descuento de stock
        if err := tx.Save(&pedido).Error; err != nil {
            tx.Rollback()
            http.Error(w, "Error al actualizar el estado del pedido", http.StatusInternalServerError)
            return
        }
        if err := tx.Commit().Error; err != nil {
            http.Error(w, "Error al confirmar cambios", http.StatusInternalServerError)
            return
        }
        // Broadcast de cambio de estado (incluye total)
        var detalles []models.DetallePedido
        var total float64
        if err := db.GDB.Where("id_pedido = ?", pedido.ID).Find(&detalles).Error; err == nil {
            for _, d := range detalles { total += d.SubTotal }
        }
        broadcastOrderState(orderEvent{
            ID:         pedido.ID,
            Estado:     pedido.Estado,
            Origen:     pedido.Origen,
            Fecha:      time.Now().Format(time.RFC3339),
            IDMesa:     func() uint { if pedido.IDMesa!=nil { return *pedido.IDMesa }; return uint(0)}(),
            Total:      total,
            MetodoPago: pedido.MetodoPago,
            Comentario: pedido.Comentario,
        })
        w.WriteHeader(http.StatusOK)
        return
    }

    // Otros estados: solo guardar
    if err := db.GDB.Save(&pedido).Error; err != nil {
        http.Error(w, "Error al actualizar el estado del pedido", http.StatusInternalServerError)
        return
    }
    // Broadcast para otros estados (evitar duplicar "pendiente")
    if strings.ToLower(pedido.Estado) != "pendiente" {
        var detalles []models.DetallePedido
        var total float64
        if err := db.GDB.Where("id_pedido = ?", pedido.ID).Find(&detalles).Error; err == nil {
            for _, d := range detalles { total += d.SubTotal }
        }
        broadcastOrderState(orderEvent{
            ID:         pedido.ID,
            Estado:     pedido.Estado,
            Origen:     pedido.Origen,
            Fecha:      time.Now().Format(time.RFC3339),
            IDMesa:     func() uint { if pedido.IDMesa!=nil { return *pedido.IDMesa }; return uint(0)}(),
            Total:      total,
            MetodoPago: pedido.MetodoPago,
            Comentario: pedido.Comentario,
        })
    }
    w.WriteHeader(http.StatusOK)
}

// descontarStockPorPedido descuenta del stock de insumos segÃºn los productos del pedido
func descontarStockPorPedido(tx *gorm.DB, idPedido uint) error {
    var detalles []models.DetallePedido
    if err := tx.Where("id_pedido = ?", idPedido).Find(&detalles).Error; err != nil {
        return err
    }

    // Reunir todos los productos del pedido
    prodIDs := make([]uint, 0, len(detalles))
    for _, d := range detalles {
        prodIDs = append(prodIDs, d.IDProducto)
    }
    if len(prodIDs) == 0 {
        return nil
    }

    // Obtener relaciones producto_insumo
    var relaciones []models.ProductoInsumo
    if err := tx.Where("id_producto IN ?", prodIDs).Find(&relaciones).Error; err != nil {
        return err
    }

    // Construir mapa de consumo por insumo
    acumulado := make(map[uint]float64)
    for _, d := range detalles {
        for _, r := range relaciones {
            if r.IDProducto == d.IDProducto {
                acumulado[r.IDInsumo] += float64(d.Cantidad) * r.CantidadUsada
            }
        }
    }

    // Descontar
    for idIns, cant := range acumulado {
        if err := tx.Model(&models.Insumo{}).
            Where("id = ?", idIns).
            UpdateColumn("stock_actual", gorm.Expr("stock_actual - ?", cant)).Error; err != nil {
            return err
        }
    }
    return nil
}

// verifica si hay stock suficiente para los insumos requeridos por el pedido
func verificarStockSuficientePorPedido(tx *gorm.DB, idPedido uint) error {
    // Calcular consumo requerido por insumo usando producto_insumo
    var detalles []models.DetallePedido
    if err := tx.Where("id_pedido = ?", idPedido).Find(&detalles).Error; err != nil {
        return err
    }
    prodIDs := make([]uint, 0, len(detalles))
    for _, d := range detalles {
        prodIDs = append(prodIDs, d.IDProducto)
    }
    if len(prodIDs) == 0 {
        return nil
    }
    var relaciones []models.ProductoInsumo
    if err := tx.Where("id_producto IN ?", prodIDs).Find(&relaciones).Error; err != nil {
        return err
    }

    acumulado := make(map[uint]float64)
    for _, d := range detalles {
        for _, r := range relaciones {
            if r.IDProducto == d.IDProducto {
                acumulado[r.IDInsumo] += float64(d.Cantidad) * r.CantidadUsada
            }
        }
    }

    if len(acumulado) == 0 {
        return nil
    }

    var insumos []models.Insumo
    ids := make([]uint, 0, len(acumulado))
    for id := range acumulado {
        ids = append(ids, id)
    }
    if err := tx.Where("id IN ?", ids).Find(&insumos).Error; err != nil {
        return err
    }

    var faltantes []string
    for _, ins := range insumos {
        requerido := acumulado[ins.ID]
        if ins.StockActual < requerido {
            faltantes = append(faltantes, fmt.Sprintf("%s (requiere %.3f %s, disponible %.3f)", ins.Nombre, requerido, ins.UnidadMedida, ins.StockActual))
        }
    }
    if len(faltantes) > 0 {
        return fmt.Errorf("Stock insuficiente: %s", strings.Join(faltantes, "; "))
    }
    return nil
}

// descontarStockComercialPorPedido descuenta stock solo para productos comerciales asociados a un pedido
func descontarStockComercialPorPedido(tx *gorm.DB, idPedido uint) error {
    var detalles []models.DetallePedido
    if err := tx.Where("id_pedido = ?", idPedido).Find(&detalles).Error; err != nil {
        return err
    }
    if len(detalles) == 0 {
        return nil
    }

    // Obtener productos involucrados
    prodIDs := make([]uint, 0, len(detalles))
    for _, d := range detalles { prodIDs = append(prodIDs, d.IDProducto) }
    var productos []models.Producto
    if err := tx.Where("id IN ?", prodIDs).Find(&productos).Error; err != nil { return err }
    pmap := make(map[uint]models.Producto, len(productos))
    for _, p := range productos { pmap[p.ID] = p }

    // Reunir insumos vinculados directamente al producto (como producto comercial)
    insSet := make(map[uint]struct{})
    for _, d := range detalles {
        if p, ok := pmap[d.IDProducto]; ok && p.IDInsumo.Valid {
            insSet[uint(p.IDInsumo.Int64)] = struct{}{}
        }
    }
    if len(insSet) == 0 { return nil }

    insIDs := make([]uint, 0, len(insSet))
    for id := range insSet { insIDs = append(insIDs, id) }
    var insumos []models.Insumo
    if err := tx.Where("id IN ?", insIDs).Find(&insumos).Error; err != nil { return err }
    imap := make(map[uint]models.Insumo, len(insumos))
    for _, ins := range insumos { imap[ins.ID] = ins }

    // Descontar solo para insumos tipo PRODUCTOS
    for _, d := range detalles {
        p, ok := pmap[d.IDProducto]
        if !ok || !p.IDInsumo.Valid { continue }
        insID := uint(p.IDInsumo.Int64)
        ins, ok := imap[insID]
        if !ok || ins.TipoCompra != "PRODUCTOS" { continue }
        consumo := p.ConsumoPorUnidad
        if consumo <= 0 { consumo = 1 }
        cant := float64(d.Cantidad) * consumo
        if err := tx.Model(&models.Insumo{}).
            Where("id = ?", insID).
            UpdateColumn("stock_actual", gorm.Expr("stock_actual - ?", cant)).Error; err != nil {
            return err
        }
    }
    return nil
}

type MetodoPagoPedido struct {
	MetodoPago string `json:"metodo_pago"`
}

  func ModificarMetodoPagoPedido(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var metodoPagoPedido MetodoPagoPedido

	if err := json.NewDecoder(r.Body).Decode(&metodoPagoPedido); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var pedido models.Pedido
	if err := db.GDB.First(&pedido, id).Error; err != nil {
		http.Error(w, "Pedido no encontrado", http.StatusNotFound)
		return
	}

	pedido.MetodoPago = metodoPagoPedido.MetodoPago
	if err := db.GDB.Save(&pedido).Error; err != nil {
		http.Error(w, "Error al actualizar el mÃ©todo de pago del pedido", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
  }



// verificarStockComercialParaPedido valida que exista stock suficiente para los productos
// comerciales (insumos con tipo_compra = 'PRODUCTOS') segun su consumo_por_unidad
func verificarStockComercialParaPedido(dbx *gorm.DB, items []Productos) error {
    if len(items) == 0 { return nil }
    // Reunir ids de productos
    prodIDs := make([]uint, 0, len(items))
    for _, it := range items { prodIDs = append(prodIDs, it.ID) }
    // Cargar productos
    var productos []models.Producto
    if err := dbx.Where("id IN ?", prodIDs).Find(&productos).Error; err != nil { return err }
    pmap := make(map[uint]models.Producto, len(productos))
    for _, p := range productos { pmap[p.ID] = p }
    // Reunir insumos vinculados
    insSet := make(map[uint]struct{})
    for _, it := range items {
        if p, ok := pmap[it.ID]; ok && p.IDInsumo.Valid { insSet[uint(p.IDInsumo.Int64)] = struct{}{} }
    }
    if len(insSet) == 0 { return nil }
    insIDs := make([]uint, 0, len(insSet))
    for id := range insSet { insIDs = append(insIDs, id) }
    var insumos []models.Insumo
    if err := dbx.Where("id IN ?", insIDs).Find(&insumos).Error; err != nil { return err }
    imap := make(map[uint]models.Insumo, len(insumos))
    for _, ins := range insumos { imap[ins.ID] = ins }
    // Validar requerimientos
    for _, it := range items {
        p, ok := pmap[it.ID]
        if !ok || !p.IDInsumo.Valid { continue }
        insID := uint(p.IDInsumo.Int64)
        ins, ok := imap[insID]
        if !ok || strings.ToUpper(ins.TipoCompra) != "PRODUCTOS" { continue }
        consumo := p.ConsumoPorUnidad
        if consumo <= 0 { consumo = 1 }
        requerido := float64(it.Cantidad) * consumo
        if ins.StockActual < requerido {
            // obtener nombre si es posible
            nombre := p.Nombre
            if strings.TrimSpace(nombre) == "" { nombre = fmt.Sprintf("ID %d", p.ID) }
            return fmt.Errorf("Sin stock para %s", nombre)
        }
    }
    return nil
}

// verificarCupoDiarioParaPedido valida cupos diarios para productos SIN insumo
func verificarCupoDiarioParaPedido(dbx *gorm.DB, items []Productos) error {
    if len(items) == 0 { return nil }
    // Modo de aplicación: BLOCK (default) o WARN
    mode := strings.ToUpper(strings.TrimSpace(getEnv("QUOTA_ENFORCEMENT", "BLOCK")))
    if mode != "BLOCK" { return nil } // si es WARN, no bloquear en backend

    // Agrupar cantidades solicitadas por producto
    req := make(map[uint]uint)
    ids := make([]uint, 0, len(items))
    for _, it := range items { ids = append(ids, it.ID); req[it.ID] += it.Cantidad }

    // Cargar productos y filtrar los que NO tienen insumo
    var productos []models.Producto
    if err := dbx.Where("id IN ?", ids).Find(&productos).Error; err != nil { return err }
    noStock := make([]uint, 0)
    for _, p := range productos { if !p.IDInsumo.Valid { noStock = append(noStock, p.ID) } }
    if len(noStock) == 0 { return nil }

    // Cupos del día (hoy)
    today := time.Now()
    var cupos []models.CupoDiario
    if err := dbx.Where("fecha = ? AND id_producto IN ?", today.Format("2006-01-02"), noStock).Find(&cupos).Error; err != nil { return err }
    cMap := make(map[uint]models.CupoDiario, len(cupos))
    for _, c := range cupos { cMap[c.IDProducto] = c }

    // Vendidos hoy (pendiente + completado)
    type sold struct { IDProducto uint; Vendido uint }
    var vendidos []sold
    if err := dbx.Raw(`
        select dp.id_producto, coalesce(sum(dp.cantidad),0) as vendido
        from detalle_pedido dp join pedidos pe on pe.id = dp.id_pedido
        where date(pe.fecha) = ? and lower(pe.estado) in ('pendiente','completado') and dp.id_producto in ?
        group by dp.id_producto
    `, today.Format("2006-01-02"), noStock).Scan(&vendidos).Error; err != nil { return err }
    vMap := make(map[uint]uint, len(vendidos))
    for _, v := range vendidos { vMap[v.IDProducto] = v.Vendido }

    // Validar contra cupos de productos que lo tengan y estén abiertos
    // Si no hay registro de cupo, no aplica restricción
    for _, pid := range noStock {
        solic := req[pid]
        c, ok := cMap[pid]
        if !ok { continue }
        if strings.ToLower(c.Estado) == "cerrado" { return fmt.Errorf("Producto cerrado por cupo diario") }
        vendido := vMap[pid]
        if int(vendido)+int(solic) > int(c.Cupo) {
            return fmt.Errorf("Cupo diario insuficiente para producto ID %d", pid)
        }
    }
    return nil
}

// getEnv obtiene variable de entorno con default
func getEnv(key, def string) string {
    v := strings.TrimSpace(os.Getenv(key))
    if v == "" { return def }
    return v
}
