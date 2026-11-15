package pedidos

import "errors"

// CrearPedido registra un nuevo pedido.
func CrearPedido(clienteID int, codigoProducto string, cantidad int) error {
	return errors.New("creación de pedido pendiente de implementar")
}

// CalcularTotal calcula el valor total de una compra.
func CalcularTotal(precio float64, cantidad int) (float64, error) {
	if precio < 0 || cantidad <= 0 {
		return 0, errors.New("precio o cantidad no válidos")
	}

	return precio * float64(cantidad), nil
}

// ConsultarPedido busca un pedido por su identificador.
func ConsultarPedido(id int) (string, error) {
	return "", errors.New("consulta de pedido pendiente de implementar")
}
