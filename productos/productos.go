package productos

import (
	"errors"
	"sync"
)

// Errores que permiten identificar problemas con los productos.
var (
	ErrProductoExistente    = errors.New("el producto ya existe")
	ErrProductoNoEncontrado = errors.New("producto no encontrado")
)

// Producto representa un artículo de la ferretería.
type Producto struct {
	codigo string
	nombre string
	precio float64
	stock  int
}

// NewProducto crea un producto y valida sus datos.
func NewProducto(
	codigo string,
	nombre string,
	precio float64,
	stock int,
) (*Producto, error) {

	if codigo == "" || nombre == "" {
		return nil, errors.New("el código y el nombre son obligatorios")
	}

	if precio < 0 || stock < 0 {
		return nil, errors.New("el precio y el stock no pueden ser negativos")
	}

	return &Producto{
		codigo: codigo,
		nombre: nombre,
		precio: precio,
		stock:  stock,
	}, nil
}

// Codigo devuelve el código del producto.
func (p *Producto) Codigo() string {
	return p.codigo
}

// Nombre devuelve el nombre del producto.
func (p *Producto) Nombre() string {
	return p.nombre
}

// Precio devuelve el precio del producto.
func (p *Producto) Precio() float64 {
	return p.precio
}

// Stock devuelve las existencias disponibles.
func (p *Producto) Stock() int {
	return p.stock
}

// SetPrecio modifica el precio después de validarlo.
func (p *Producto) SetPrecio(nuevoPrecio float64) error {

	if nuevoPrecio < 0 {
		return errors.New("el precio no puede ser negativo")
	}

	p.precio = nuevoPrecio
	return nil
}

// SetStock modifica las existencias del producto.
func (p *Producto) SetStock(nuevoStock int) error {

	if nuevoStock < 0 {
		return errors.New("el stock no puede ser negativo")
	}

	p.stock = nuevoStock
	return nil
}

// Descripcion devuelve un resumen del producto.
func (p *Producto) Descripcion() string {
	return "Producto: " + p.nombre
}

// DatosProducto representa la información que devolverá la API.
// Los campos exportados permiten convertir los datos a JSON.
type DatosProducto struct {
	Codigo string  `json:"codigo"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

// GestorProductos administra el catálogo de la ferretería.
// El mutex protege las operaciones concurrentes.
type GestorProductos struct {
	mu       sync.RWMutex
	catalogo map[string]*Producto
}

// NewGestorProductos crea un gestor con un catálogo inicializado.
func NewGestorProductos() *GestorProductos {

	return &GestorProductos{
		catalogo: make(map[string]*Producto),
	}
}

// RegistrarProducto agrega un producto al catálogo.
func (g *GestorProductos) RegistrarProducto(
	codigo string,
	nombre string,
	precio float64,
) error {

	// Bloquear el catálogo durante el registro.
	g.mu.Lock()
	defer g.mu.Unlock()

	// Comprobar si el código ya está registrado.
	if _, existe := g.catalogo[codigo]; existe {
		return ErrProductoExistente
	}

	// Crear y validar el producto.
	producto, err := NewProducto(codigo, nombre, precio, 0)

	if err != nil {
		return err
	}

	// Guardar el producto en el catálogo.
	g.catalogo[codigo] = producto

	return nil
}

// ConsultarProducto busca un producto mediante su código.
func (g *GestorProductos) ConsultarProducto(
	codigo string,
) (string, float64, error) {

	datos, err := g.ConsultarDetalle(codigo)

	if err != nil {
		return "", 0, err
	}

	return datos.Nombre, datos.Precio, nil
}

// ConsultarDetalle devuelve los datos completos de un producto.
// Este método será utilizado por nuestros servicios web.
func (g *GestorProductos) ConsultarDetalle(
	codigo string,
) (DatosProducto, error) {

	// Permitir varias consultas simultáneas.
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Buscar el producto en el catálogo.
	producto, existe := g.catalogo[codigo]

	if !existe {
		return DatosProducto{}, ErrProductoNoEncontrado
	}

	// Devolver una copia de los datos, no el puntero interno.
	return DatosProducto{
		Codigo: producto.Codigo(),
		Nombre: producto.Nombre(),
		Precio: producto.Precio(),
		Stock:  producto.Stock(),
	}, nil
}

// ActualizarStock establece las existencias disponibles.
func (g *GestorProductos) ActualizarStock(
	codigo string,
	cantidad int,
) error {

	// Bloquear el catálogo durante la modificación.
	g.mu.Lock()
	defer g.mu.Unlock()

	// Buscar el producto.
	producto, existe := g.catalogo[codigo]

	if !existe {
		return ErrProductoNoEncontrado
	}

	// Validar y modificar el stock.
	return producto.SetStock(cantidad)
}
