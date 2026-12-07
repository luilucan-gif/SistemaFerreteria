package clientes

import (
	"errors"
	"strings"
)

// Cliente representa un cliente de la ferretería.
type Cliente struct {
	id     int
	nombre string
	correo string
}

// clientesRegistrados almacena los clientes por su ID.
var clientesRegistrados = make(map[int]*Cliente)

// NewCliente crea un cliente validando sus datos.
func NewCliente(id int, nombre string, correo string) (*Cliente, error) {
	if id <= 0 {
		return nil, errors.New("el ID debe ser positivo")
	}

	if strings.TrimSpace(nombre) == "" {
		return nil, errors.New("el nombre es obligatorio")
	}

	if !strings.Contains(correo, "@") {
		return nil, errors.New("correo electrónico no válido")
	}

	return &Cliente{
		id:     id,
		nombre: nombre,
		correo: correo,
	}, nil
}

// ID devuelve el identificador del cliente.
func (c *Cliente) ID() int {
	return c.id
}

// Nombre devuelve el nombre del cliente.
func (c *Cliente) Nombre() string {
	return c.nombre
}

// Correo devuelve el correo del cliente.
func (c *Cliente) Correo() string {
	return c.correo
}

// SetNombre modifica el nombre después de validarlo.
func (c *Cliente) SetNombre(nuevoNombre string) error {
	if strings.TrimSpace(nuevoNombre) == "" {
		return errors.New("el nombre no puede estar vacío")
	}

	c.nombre = nuevoNombre
	return nil
}

// SetCorreo modifica el correo después de validarlo.
func (c *Cliente) SetCorreo(nuevoCorreo string) error {
	if !strings.Contains(nuevoCorreo, "@") {
		return errors.New("correo electrónico no válido")
	}

	c.correo = nuevoCorreo
	return nil
}

// RegistrarCliente registra un cliente nuevo.
func RegistrarCliente(id int, nombre string, correo string) error {
	if _, existe := clientesRegistrados[id]; existe {
		return errors.New("el cliente ya existe")
	}

	cliente, err := NewCliente(id, nombre, correo)
	if err != nil {
		return err
	}

	clientesRegistrados[id] = cliente
	return nil
}

// ConsultarCliente busca un cliente por su ID.
func ConsultarCliente(id int) (string, string, error) {
	cliente, existe := clientesRegistrados[id]

	if !existe {
		return "", "", errors.New("cliente no encontrado")
	}

	return cliente.Nombre(), cliente.Correo(), nil
}
