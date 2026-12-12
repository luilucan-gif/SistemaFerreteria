package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"sistemaferreteria/clientes"
	"sistemaferreteria/pedidos"
	"sistemaferreteria/productos"
)

// API conecta los servicios web con los gestores.
type API struct {
	clientes  *clientes.GestorClientes
	productos *productos.GestorProductos
	pedidos   *pedidos.GestorPedidos
}

// NewAPI crea la API utilizando los gestores existentes.
func NewAPI(
	c *clientes.GestorClientes,
	p *productos.GestorProductos,
	pe *pedidos.GestorPedidos,
) *API {

	return &API{
		clientes:  c,
		productos: p,
		pedidos:   pe,
	}
}

// Router registra los ocho servicios web.
func (a *API) Router() http.Handler {

	mux := http.NewServeMux()

	// Servicio adicional para comprobar el servidor.
	mux.HandleFunc("GET /salud", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		responderJSON(w, http.StatusOK, map[string]string{
			"estado":  "correcto",
			"sistema": "SistemaFerreteria",
		})
	})

	// Servicios de productos.
	mux.HandleFunc("POST /productos", a.registrarProducto)
	mux.HandleFunc("GET /productos/{codigo}", a.consultarProducto)
	mux.HandleFunc("PUT /productos/{codigo}/stock", a.actualizarStock)

	// Servicios de clientes.
	mux.HandleFunc("POST /clientes", a.registrarCliente)
	mux.HandleFunc("GET /clientes/{id}", a.consultarCliente)

	// Servicios de pedidos.
	mux.HandleFunc("POST /pedidos", a.crearPedido)
	mux.HandleFunc("POST /pedidos/calcular", a.calcularTotal)
	mux.HandleFunc("GET /pedidos/{id}", a.consultarPedido)

	return mux
}

// leerJSON recibe y valida un cuerpo JSON.
// Limita el tamaño de la solicitud y evita campos desconocidos.
func leerJSON(
	w http.ResponseWriter,
	r *http.Request,
	destino any,
) error {

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("JSON inválido: %w", err)
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("envía un solo objeto JSON")
	}

	return nil
}

// responderJSON envía una respuesta HTTP en formato JSON.
func responderJSON(
	w http.ResponseWriter,
	estado int,
	contenido any,
) {

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(estado)

	_ = json.NewEncoder(w).Encode(contenido)
}

// responderError devuelve un mensaje de error en JSON.
func responderError(
	w http.ResponseWriter,
	estado int,
	err error,
) {

	responderJSON(w, estado, map[string]string{
		"error": err.Error(),
	})
}

// estadoError relaciona errores del sistema con códigos HTTP.
func estadoError(err error) int {

	switch {

	case errors.Is(err, clientes.ErrClienteExistente),
		errors.Is(err, productos.ErrProductoExistente):

		return http.StatusConflict

	case errors.Is(err, clientes.ErrClienteNoEncontrado),
		errors.Is(err, productos.ErrProductoNoEncontrado),
		errors.Is(err, pedidos.ErrPedidoNoEncontrado):

		return http.StatusNotFound

	default:
		return http.StatusBadRequest
	}
}

// idRuta convierte el ID de la URL en un número entero.
func idRuta(r *http.Request) (int, error) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		return 0, errors.New("el ID debe ser un entero positivo")
	}

	return id, nil
}

// ==================================================
// SERVICIO 1: REGISTRAR PRODUCTO
// POST /productos
// ==================================================

func (a *API) registrarProducto(
	w http.ResponseWriter,
	r *http.Request,
) {

	var entrada struct {
		Codigo string  `json:"codigo"`
		Nombre string  `json:"nombre"`
		Precio float64 `json:"precio"`
	}

	if err := leerJSON(w, r, &entrada); err != nil {
		responderError(w, http.StatusBadRequest, err)
		return
	}

	err := a.productos.RegistrarProducto(
		entrada.Codigo,
		entrada.Nombre,
		entrada.Precio,
	)

	if err != nil {
		responderError(w, estadoError(err), err)
		return
	}

	responderJSON(w, http.StatusCreated, map[string]string{
		"mensaje": "Producto registrado",
		"codigo":  entrada.Codigo,
	})
}

// ==================================================
// SERVICIO 2: CONSULTAR PRODUCTO
// GET /productos/{codigo}
// ==================================================

func (a *API) consultarProducto(
	w http.ResponseWriter,
	r *http.Request,
) {

	codigo := r.PathValue("codigo")

	datos, err := a.productos.ConsultarDetalle(codigo)

	if err != nil {
		responderError(w, estadoError(err), err)
		return
	}

	responderJSON(w, http.StatusOK, datos)
}

// ==================================================
// SERVICIO 3: ACTUALIZAR STOCK
// PUT /productos/{codigo}/stock
// ==================================================

func (a *API) actualizarStock(
	w http.ResponseWriter,
	r *http.Request,
) {

	var entrada struct {
		Cantidad *int `json:"cantidad"`
	}

	if err := leerJSON(w, r, &entrada); err != nil {
		responderError(w, http.StatusBadRequest, err)
		return
	}

	if entrada.Cantidad == nil {
		responderError(
			w,
			http.StatusBadRequest,
			errors.New("falta el campo cantidad"),
		)
		return
	}

	codigo := r.PathValue("codigo")

	err := a.productos.ActualizarStock(
		codigo,
		*entrada.Cantidad,
	)

	if err != nil {
		responderError(w, estadoError(err), err)
		return
	}

	responderJSON(w, http.StatusOK, map[string]any{
		"mensaje":  "Stock actualizado",
		"cantidad": *entrada.Cantidad,
	})
}

// ==================================================
// SERVICIO 4: REGISTRAR CLIENTE
// POST /clientes
// ==================================================

func (a *API) registrarCliente(
	w http.ResponseWriter,
	r *http.Request,
) {

	var entrada struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
		Correo string `json:"correo"`
	}

	if err := leerJSON(w, r, &entrada); err != nil {
		responderError(w, http.StatusBadRequest, err)
		return
	}

	err := a.clientes.RegistrarCliente(
		entrada.ID,
		entrada.Nombre,
		entrada.Correo,
	)

	if err != nil {
		responderError(w, estadoError(err), err)
		return
	}

	responderJSON(w, http.StatusCreated, map[string]any{
		"mensaje": "Cliente registrado",
		"id":      entrada.ID,
	})
}

// ==================================================
// SERVICIO 5: CONSULTAR CLIENTE
// GET /clientes/{id}
// ==================================================

func (a *API) consultarCliente(
	w http.ResponseWriter,
	r *http.Request,
) {

	id, err := idRuta(r)

	if err != nil {
		responderError(w, http.StatusBadRequest, err)
		return
	}

	nombre, correo, err := a.clientes.ConsultarCliente(id)

	if err != nil {
		responderError(w, estadoError(err), err)
		return
	}

	responderJSON(w, http.StatusOK, struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
		Correo string `json:"correo"`
	}{
		ID:     id,
		Nombre: nombre,
		Correo: correo,
	})
}

// ==================================================
// SERVICIO 6: CREAR PEDIDO
// POST /pedidos
// ==================================================

func (a *API) crearPedido(
	w http.ResponseWriter,
	r *http.Request,
) {

	var entrada struct {
		ClienteID      int    `json:"cliente_id"`
		CodigoProducto string `json:"codigo_producto"`
		Cantidad       int    `json:"cantidad"`
	}

	if err := leerJSON(w, r, &entrada); err != nil {
		responderError(w, http.StatusBadRequest, err)
		return
	}

	err := a.pedidos.CrearPedido(
		entrada.ClienteID,
		entrada.CodigoProducto,
		entrada.Cantidad,
	)

	if err != nil {
		responderError(w, estadoError(err), err)
		return
	}

	responderJSON(w, http.StatusCreated, map[string]string{
		"mensaje": "Pedido creado correctamente",
	})
}

// ==================================================
// SERVICIO 7: CALCULAR TOTAL
// POST /pedidos/calcular
// ==================================================

func (a *API) calcularTotal(
	w http.ResponseWriter,
	r *http.Request,
) {

	var entrada struct {
		Precio   float64 `json:"precio"`
		Cantidad int     `json:"cantidad"`
	}

	if err := leerJSON(w, r, &entrada); err != nil {
		responderError(w, http.StatusBadRequest, err)
		return
	}

	total, err := pedidos.CalcularTotal(
		entrada.Precio,
		entrada.Cantidad,
	)

	if err != nil {
		responderError(w, estadoError(err), err)
		return
	}

	responderJSON(w, http.StatusOK, map[string]float64{
		"total": total,
	})
}

// ==================================================
// SERVICIO 8: CONSULTAR PEDIDO
// GET /pedidos/{id}
// ==================================================

func (a *API) consultarPedido(
	w http.ResponseWriter,
	r *http.Request,
) {

	id, err := idRuta(r)

	if err != nil {
		responderError(w, http.StatusBadRequest, err)
		return
	}

	datos, err := a.pedidos.ConsultarDetalle(id)

	if err != nil {
		responderError(w, estadoError(err), err)
		return
	}

	responderJSON(w, http.StatusOK, datos)
}
