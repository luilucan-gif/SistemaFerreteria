package pedidos

import (
	"errors"
	"fmt"
	"sistemaferreteria/clientes"
	"sistemaferreteria/productos"
)

// Pedido representa una compra realizada por un cliente.
type Pedido struct {
	id             int
	clienteID      int
	codigoProducto string
	cantidad       int
	total          float64
}

// Almacena pedidos utilizando su ID como clave.
var pedidosRegistrados = make(map[int]*Pedido)
var siguienteID = 1

// NewPedido construye un pedido y valida sus datos.
func NewPedido(id int, clienteID int, codigoProducto string,
	cantidad int, total float64) (*Pedido, error) {

	if id <= 0 || clienteID <= 0 {
		return nil, errors.New("identificadores no válidos")
	}

	if codigoProducto == "" || cantidad <= 0 {
		return nil, errors.New("producto o cantidad no válidos")
	}

	if total < 0 {
		return nil, errors.New("el total no puede ser negativo")
	}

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

// Total devuelve el valor total del pedido.
func (p *Pedido) Total() float64 {
	return p.total
}

// CrearPedido registra un pedido nuevo.
func CrearPedido(clienteID int, codigoProducto string,
	cantidad int) error {

	// Comprobar que el cliente exista.
	_, _, err := clientes.ConsultarCliente(clienteID)
	if err != nil {
		return fmt.Errorf("cliente: %w", err)
	}

	// Comprobar que el producto exista.
	_, precio, err := productos.ConsultarProducto(codigoProducto)
	if err != nil {
		return fmt.Errorf("producto: %w", err)
	}

	// Calcular el total del pedido.
	total, err := CalcularTotal(precio, cantidad)
	if err != nil {
		return err
	}

	// Construir el pedido validando sus datos.
	pedido, err := NewPedido(
		siguienteID, clienteID, codigoProducto, cantidad, total,
	)
	if err != nil {
		return err
	}

	// Guardarlo y actualizar el siguiente ID.
	pedidosRegistrados[pedido.ID()] = pedido
	siguienteID++

	return nil
}

// CalcularTotal calcula el valor de una compra.
func CalcularTotal(precio float64, cantidad int) (float64, error) {
	if precio < 0 || cantidad <= 0 {
		return 0, errors.New("precio o cantidad no válidos")
	}

	return precio * float64(cantidad), nil
}

// ConsultarPedido busca un pedido por su identificador.
func ConsultarPedido(id int) (string, error) {
	pedido, existe := pedidosRegistrados[id]

	if !existe {
		return "", errors.New("pedido no encontrado")
	}

	resumen := fmt.Sprintf(
		"Pedido #%d | Cliente: %d | Producto: %s | Cantidad: %d | Total: $%.2f",
		pedido.id,
		pedido.clienteID,
		pedido.codigoProducto,
		pedido.cantidad,
		pedido.total,
	)

	return resumen, nil
}

// Descripcion devuelve un resumen del pedido.
func (p *Pedido) Descripcion() string {
	return fmt.Sprintf(
		"Pedido #%d - Producto: %s - Total: $%.2f",
		p.id,
		p.codigoProducto,
		p.total,
	)
}
