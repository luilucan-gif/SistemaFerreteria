package clientes

import (
	"errors"
	"strings"
	"sync"
)

// Errores que permiten identificar problemas al gestionar clientes.
var (
	ErrClienteExistente    = errors.New("el cliente ya existe")
	ErrClienteNoEncontrado = errors.New("cliente no encontrado")
)

// Cliente representa un cliente de la ferretería.
type Cliente struct {
	id     int
	nombre string
	correo string
}

// NewCliente crea un cliente y valida sus datos.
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

// Correo devuelve el correo electrónico.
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

// GestorClientes administra los clientes de la ferretería.
// Contiene el almacenamiento y la protección de concurrencia.
type GestorClientes struct {
	mu       sync.RWMutex
	clientes map[int]*Cliente
}

// NewGestorClientes crea un gestor con un mapa inicializado.
func NewGestorClientes() *GestorClientes {

	return &GestorClientes{
		clientes: make(map[int]*Cliente),
	}
}

// RegistrarCliente agrega un cliente mediante el gestor.
func (g *GestorClientes) RegistrarCliente(
	id int,
	nombre string,
	correo string,
) error {

	// Bloquear el almacenamiento durante el registro.
	g.mu.Lock()
	defer g.mu.Unlock()

	// Evitar identificadores duplicados.
	if _, existe := g.clientes[id]; existe {
		return ErrClienteExistente
	}

	// Construir y validar el nuevo cliente.
	cliente, err := NewCliente(id, nombre, correo)

	if err != nil {
		return err
	}

	// Guardar el cliente en el mapa del gestor.
	g.clientes[id] = cliente

	return nil
}

// ConsultarCliente busca un cliente por su identificador.
func (g *GestorClientes) ConsultarCliente(
	id int,
) (string, string, error) {

	// Permitir consultas simultáneas de forma segura.
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Buscar el cliente registrado.
	cliente, existe := g.clientes[id]

	if !existe {
		return "", "", ErrClienteNoEncontrado
	}

	// Devolver nombre y correo.
	return cliente.Nombre(), cliente.Correo(), nil
}
