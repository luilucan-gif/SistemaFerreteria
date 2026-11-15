package clientes

import "errors"

// RegistrarCliente registra un nuevo cliente.
func RegistrarCliente(id int, nombre string, correo string) error {
	return errors.New("registro de cliente pendiente de implementar")
}

// ConsultarCliente busca un cliente por su identificador.
func ConsultarCliente(id int) (string, string, error) {
	return "", "", errors.New("consulta de cliente pendiente de implementar")
}
