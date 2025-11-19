package routers

import (
	c "backend-restaurant-delitto/internal/controllers"
	r "backend-restaurant-delitto/internal/reports"
	"net/http"

	"github.com/gorilla/mux"
)

func InitEndPoints(r *mux.Router) {
	api := r.PathPrefix("/api").Subrouter()
	endPointsAPI(api)
	reports(api)
}

func endPointsAPI(api *mux.Router) {
    v1 := api.PathPrefix("/v1").Subrouter()

	v1.HandleFunc("/login", c.Auth.AuthLoginWeb).Methods(http.MethodPost)

	v1Usuarios := v1.PathPrefix("/usuarios").Subrouter()
	v1Usuarios.HandleFunc("/{id}", c.ObtenerUsuario).Methods(http.MethodGet)
	v1Usuarios.HandleFunc("/{id}", c.ModificarUsuario).Methods(http.MethodPut)
	v1Usuarios.HandleFunc("", c.ObtenerUsuarios).Methods(http.MethodGet)
	v1Usuarios.HandleFunc("", c.AgregarUsuario).Methods(http.MethodPost)

	v1Producto := v1.PathPrefix("/productos").Subrouter()
	// Paginado primero para evitar colisión con {id}
	v1Producto.HandleFunc("/paginado", c.ObtenerProductosPaginado).Methods(http.MethodGet)
	v1Producto.HandleFunc("/{id:[0-9]+}/insumos", c.ObtenerInsumosDeProducto).Methods(http.MethodGet)
	v1Producto.HandleFunc("/{id:[0-9]+}/insumos", c.AsignarInsumosAProducto).Methods(http.MethodPost)
	v1Producto.HandleFunc("/{id:[0-9]+}", c.ObtenerProducto).Methods(http.MethodGet)
	v1Producto.HandleFunc("/{id:[0-9]+}", c.ModificarProducto).Methods(http.MethodPut)
	v1Producto.HandleFunc("", c.ObtenerProductos).Methods(http.MethodGet)
	v1Producto.HandleFunc("", c.AgregarProducto).Methods(http.MethodPost)

	v1Proveedor := v1.PathPrefix("/proveedores").Subrouter()
	v1Proveedor.HandleFunc("/{id}", c.ObtenerProveedor).Methods(http.MethodGet)
	v1Proveedor.HandleFunc("/{id}", c.ModificarProveedor).Methods(http.MethodPut)
	v1Proveedor.HandleFunc("", c.ObtenerProveedores).Methods(http.MethodGet)
	v1Proveedor.HandleFunc("", c.AgregarProveedor).Methods(http.MethodPost)

	// Clientes
	v1Cliente := v1.PathPrefix("/clientes").Subrouter()
	v1Cliente.HandleFunc("/{id:[0-9]+}", c.ObtenerCliente).Methods(http.MethodGet)
	v1Cliente.HandleFunc("/{id:[0-9]+}", c.ModificarCliente).Methods(http.MethodPut)
	v1Cliente.HandleFunc("/{id:[0-9]+}", c.EliminarCliente).Methods(http.MethodDelete)
	v1Cliente.HandleFunc("", c.ObtenerClientes).Methods(http.MethodGet)
	v1Cliente.HandleFunc("", c.AgregarCliente).Methods(http.MethodPost)

	v1Insumo := v1.PathPrefix("/insumos").Subrouter()
	v1Insumo.HandleFunc("/{id}", c.ObtenerInsumo).Methods(http.MethodGet)
	v1Insumo.HandleFunc("/{id}", c.ModificarInsumo).Methods(http.MethodPut)
	v1Insumo.HandleFunc("", c.ObtenerInsumos).Methods(http.MethodGet)
	v1Insumo.HandleFunc("", c.AgregarInsumo).Methods(http.MethodPost)

	v1CategoriaProducto := v1.PathPrefix("/categorias-productos").Subrouter()
	v1CategoriaProducto.HandleFunc("/{id}", c.ObtenerCategoria).Methods(http.MethodGet)
	v1CategoriaProducto.HandleFunc("/{id}", c.ModificarCategoria).Methods(http.MethodPut)
	v1CategoriaProducto.HandleFunc("", c.ObtenerCategorias).Methods(http.MethodGet)
	v1CategoriaProducto.HandleFunc("", c.AgregarCategoria).Methods(http.MethodPost)

	v1CategoriaInsumos := v1.PathPrefix("/categorias-insumos").Subrouter()
	v1CategoriaInsumos.HandleFunc("/{id}", c.ObtenerCategoriaInsumo).Methods(http.MethodGet)
	v1CategoriaInsumos.HandleFunc("/{id}", c.ModificarCategoriaInsumo).Methods(http.MethodPut)
	v1CategoriaInsumos.HandleFunc("", c.ObtenerCategoriasInsumos).Methods(http.MethodGet)
	v1CategoriaInsumos.HandleFunc("", c.AgregarCategoriaInsumos).Methods(http.MethodPost)

	// Gastos por Insumo (reporte JSON)
	v1GastosInsumos := v1.PathPrefix("/gastos-insumos").Subrouter()
	v1GastosInsumos.HandleFunc("", c.ObtenerGastosInsumos).Methods(http.MethodGet)
	v1GastosInsumos.HandleFunc("/serie", c.ObtenerGastosInsumosSerie).Methods(http.MethodGet)

	// Categorías Comerciales
	v1CategoriaReventa := v1.PathPrefix("/categorias-reventa").Subrouter()
	v1CategoriaReventa.HandleFunc("/{id}", c.ObtenerCategoriaReventa).Methods(http.MethodGet)
	v1CategoriaReventa.HandleFunc("/{id}", c.ModificarCategoriaReventa).Methods(http.MethodPut)
	v1CategoriaReventa.HandleFunc("", c.ObtenerCategoriasReventa).Methods(http.MethodGet)
	v1CategoriaReventa.HandleFunc("", c.AgregarCategoriaReventa).Methods(http.MethodPost)

	v1Mesa := v1.PathPrefix("/mesas").Subrouter()
	v1Mesa.HandleFunc("/liberar/{id}", c.LiberarMesa).Methods(http.MethodPut)
	v1Mesa.HandleFunc("/{id}", c.ObtenerMesa).Methods(http.MethodGet)
	v1Mesa.HandleFunc("/{id}", c.ModificarMesa).Methods(http.MethodPut)
	v1Mesa.HandleFunc("", c.ObtenerMesas).Methods(http.MethodGet)
	v1Mesa.HandleFunc("", c.AgregarMesa).Methods(http.MethodPost)

	v1Pedido := v1.PathPrefix("/pedidos").Subrouter()
	v1Pedido.HandleFunc("", c.RegistrarPedido).Methods(http.MethodPost)
	v1Pedido.HandleFunc("", c.ObtenerPedidos).Methods(http.MethodGet)
	v1Pedido.HandleFunc("/rango", c.ObtenerPedidosRango).Methods(http.MethodGet)
	v1Pedido.HandleFunc("/estado/{id}", c.ModificarEstadoPedido).Methods(http.MethodPut)
	v1Pedido.HandleFunc("/metodo-pago/{id}", c.ModificarMetodoPagoPedido).Methods(http.MethodPut)

	// Cupos diarios (menú sin stock vinculado)
	v1Cupos := v1.PathPrefix("/cupos-diarios").Subrouter()
	v1Cupos.HandleFunc("", c.ObtenerCuposDiarios).Methods(http.MethodGet)                 // ?fecha=YYYY-MM-DD
	v1Cupos.HandleFunc("/{id:[0-9]+}", c.AsignarCupoDiario).Methods(http.MethodPut)        // ?fecha=YYYY-MM-DD
	v1Cupos.HandleFunc("/masivo", c.AsignarCupoDiarioMasivo).Methods(http.MethodPost)      // ?fecha=YYYY-MM-DD
	v1Cupos.HandleFunc("/historial", c.HistorialCuposDiarios).Methods(http.MethodGet)      // ?from=&to=&id_producto=
	v1Cupos.HandleFunc("/disponibles", c.DisponiblesCuposDiarios).Methods(http.MethodGet)  // ?fecha=YYYY-MM-DD

	// Notificaciones SSE
	v1Notificaciones := v1.PathPrefix("/notificaciones").Subrouter()
	v1Notificaciones.HandleFunc("/pedidos", c.SSEPedidos).Methods(http.MethodGet)

	v1Gastos := v1.PathPrefix("/gastos").Subrouter()
	v1Gastos.HandleFunc("/{id}", c.ObtenerGasto).Methods(http.MethodGet)
	v1Gastos.HandleFunc("/{id}", c.ModificarGasto).Methods(http.MethodPut)
	v1Gastos.HandleFunc("", c.ObtenerGastos).Methods(http.MethodGet)
	v1Gastos.HandleFunc("", c.AgregarGasto).Methods(http.MethodPost)

	v1Movimientos := v1.PathPrefix("/movimientos").Subrouter()
	v1Movimientos.HandleFunc("/{id}", c.AgregarMovimiento).Methods(http.MethodPost)
	v1Movimientos.HandleFunc("/{id}", c.ObtenerMovimientos).Methods(http.MethodGet)

    // Compras de Insumos
    v1ComprasInsumos := v1.PathPrefix("/compras-insumos").Subrouter()
    v1ComprasInsumos.HandleFunc("", c.ObtenerComprasInsumos).Methods(http.MethodGet)
    v1ComprasInsumos.HandleFunc("", c.RegistrarCompraInsumos).Methods(http.MethodPost)
    v1ComprasInsumos.HandleFunc("/{id:[0-9]+}", c.ObtenerCompraInsumos).Methods(http.MethodGet)
    v1ComprasInsumos.HandleFunc("/{id:[0-9]+}", c.ModificarCompraInsumos).Methods(http.MethodPut)
}

func reports(api *mux.Router) {
    v1 := api.PathPrefix("/v1").Subrouter()

    v1Reporte := v1.PathPrefix("/reportes").Subrouter()
    v1Reporte.HandleFunc("/factura/{id}", r.FacturaPedido).Methods(http.MethodGet)
    v1Reporte.HandleFunc("/productos", r.ReporteProductos).Methods(http.MethodGet)
    v1Reporte.HandleFunc("/insumos", r.ReporteInsumos).Methods(http.MethodGet)
    v1Reporte.HandleFunc("/proveedores", r.ReporteProveedores).Methods(http.MethodGet)
    v1Reporte.HandleFunc("/diario", r.ReportePedidosDiarios).Methods(http.MethodGet)
    v1Reporte.HandleFunc("/individual/{id}", r.ReportePedidoIndividual).Methods(http.MethodGet)
    v1Reporte.HandleFunc("/pedidos-rango", r.ReportePedidosRango).Methods(http.MethodGet)
    v1Reporte.HandleFunc("/gastos-insumos", r.ReporteGastosInsumos).Methods(http.MethodGet)
    // Reporte de Conteo Semanal (PDF) - recibe payload por POST
    v1Reporte.HandleFunc("/conteos", r.ReporteConteo).Methods(http.MethodPost)
}
