package productos

import "errors"

// RegistrarProducto registra un producto nuevo.
func RegistrarProducto(codigo string, nombre string, precio float64) error {
	return errors.New("registro pendiente de implementar")
}

// ConsultarProducto busca un producto por su código.
func ConsultarProducto(codigo string) (string, float64, error) {
	return "", 0, errors.New("consulta pendiente de implementar")
}

// ActualizarStock modifica las existencias de un producto.
func ActualizarStock(codigo string, cantidad int) error {
	return errors.New("actualización pendiente de implementar")
}
