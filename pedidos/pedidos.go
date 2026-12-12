package pedidos

import (
	"errors"
	"fmt"
	"sync"

	"sistemaferreteria/clientes"
	"sistemaferreteria/productos"
)

// Errores identificables del módulo de pedidos.
var (
	ErrPedidoNoEncontrado = errors.New("pedido no encontrado")

	ErrDatosInvalidos = errors.New("precio o cantidad no válidos")
)

// Pedido representa una compra realizada por un cliente.
type Pedido struct {
	id             int
	clienteID      int
	codigoProducto string
	cantidad       int
	total          float64
}

// NewPedido crea un pedido y valida sus datos.
func NewPedido(
	id int,
	clienteID int,
	codigoProducto string,
	cantidad int,
	total float64,
) (*Pedido, error) {

	// Validar los identificadores.
	if id <= 0 || clienteID <= 0 {
		return nil, errors.New("identificadores no válidos")
	}

	// Validar el producto y la cantidad.
	if codigoProducto == "" || cantidad <= 0 {
		return nil, errors.New("producto o cantidad no válidos")
	}

	// Validar el total.
	if total < 0 {
		return nil, errors.New("el total no puede ser negativo")
	}

	// Crear el pedido.
	return &Pedido{
		id:             id,
		clienteID:      clienteID,
		codigoProducto: codigoProducto,
		cantidad:       cantidad,
		total:          total,
	}, nil
}

// ID devuelve el identificador del pedido.
func (p *Pedido) ID() int {
	return p.id
}

// Total devuelve el importe del pedido.
func (p *Pedido) Total() float64 {
	return p.total
}

// Descripcion devuelve un resumen del pedido.
// Este método permite implementar la interfaz Describible.
func (p *Pedido) Descripcion() string {

	return fmt.Sprintf(
		"Pedido #%d - Producto: %s - Total: $%.2f",
		p.id,
		p.codigoProducto,
		p.total,
	)
}

// DatosPedido representa la información pública del pedido.
// Sus campos exportados permiten generar respuestas JSON.
type DatosPedido struct {
	ID             int     `json:"id"`
	ClienteID      int     `json:"cliente_id"`
	CodigoProducto string  `json:"codigo_producto"`
	Cantidad       int     `json:"cantidad"`
	Total          float64 `json:"total"`
}

// GestorPedidos administra los pedidos registrados.
// Utiliza gestores de clientes y productos.
type GestorPedidos struct {
	mu sync.RWMutex

	pedidos     map[int]*Pedido
	siguienteID int

	gestorClientes  *clientes.GestorClientes
	gestorProductos *productos.GestorProductos
}

// NewGestorPedidos crea un gestor de pedidos.
func NewGestorPedidos(
	gestorClientes *clientes.GestorClientes,
	gestorProductos *productos.GestorProductos,
) (*GestorPedidos, error) {

	// Comprobar que los gestores necesarios existan.
	if gestorClientes == nil || gestorProductos == nil {
		return nil, errors.New("los gestores de clientes y productos son obligatorios")
	}

	return &GestorPedidos{
		pedidos:         make(map[int]*Pedido),
		siguienteID:     1,
		gestorClientes:  gestorClientes,
		gestorProductos: gestorProductos,
	}, nil
}

// CrearPedido registra un pedido nuevo.
func (g *GestorPedidos) CrearPedido(
	clienteID int,
	codigoProducto string,
	cantidad int,
) error {

	// Comprobar que el cliente exista.
	_, _, err := g.gestorClientes.ConsultarCliente(clienteID)

	if err != nil {
		return fmt.Errorf("cliente: %w", err)
	}

	// Comprobar que el producto exista.
	_, precio, err := g.gestorProductos.ConsultarProducto(codigoProducto)

	if err != nil {
		return fmt.Errorf("producto: %w", err)
	}

	// Calcular el importe de la compra.
	total, err := CalcularTotal(precio, cantidad)

	if err != nil {
		return err
	}

	// Bloquear el mapa y la numeración de pedidos.
	g.mu.Lock()
	defer g.mu.Unlock()

	// Construir el pedido con un identificador único.
	pedido, err := NewPedido(
		g.siguienteID,
		clienteID,
		codigoProducto,
		cantidad,
		total,
	)

	if err != nil {
		return err
	}

	// Guardar el pedido.
	g.pedidos[pedido.ID()] = pedido

	// Preparar el identificador del siguiente pedido.
	g.siguienteID++

	return nil
}

// CalcularTotal calcula el valor de una compra.
func CalcularTotal(
	precio float64,
	cantidad int,
) (float64, error) {

	// Comprobar que los valores sean válidos.
	if precio < 0 || cantidad <= 0 {
		return 0, ErrDatosInvalidos
	}

	// Multiplicar el precio por la cantidad.
	return precio * float64(cantidad), nil
}

// ConsultarDetalle devuelve los datos completos de un pedido.
// La información se devuelve como una copia para proteger
// los datos internos del gestor.
func (g *GestorPedidos) ConsultarDetalle(
	id int,
) (DatosPedido, error) {

	// Permitir varias consultas simultáneas.
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Buscar el pedido.
	pedido, existe := g.pedidos[id]

	if !existe {
		return DatosPedido{}, ErrPedidoNoEncontrado
	}

	// Devolver los datos del pedido.
	return DatosPedido{
		ID:             pedido.id,
		ClienteID:      pedido.clienteID,
		CodigoProducto: pedido.codigoProducto,
		Cantidad:       pedido.cantidad,
		Total:          pedido.total,
	}, nil
}

// ConsultarPedido devuelve un resumen del pedido.
func (g *GestorPedidos) ConsultarPedido(
	id int,
) (string, error) {

	// Obtener los datos del pedido.
	datos, err := g.ConsultarDetalle(id)

	if err != nil {
		return "", err
	}

	// Construir el resumen.
	resumen := fmt.Sprintf(
		"Pedido #%d | Cliente: %d | Producto: %s | Cantidad: %d | Total: $%.2f",
		datos.ID,
		datos.ClienteID,
		datos.CodigoProducto,
		datos.Cantidad,
		datos.Total,
	)

	return resumen, nil
}
