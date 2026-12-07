package productos

import "errors"

// catalogo almacena los productos utilizando su código como clave.
var catalogo = make(map[string]*Producto)

// RegistrarProducto agrega un producto al catálogo.
func RegistrarProducto(codigo string, nombre string, precio float64) error {
	if _, existe := catalogo[codigo]; existe {
		return errors.New("el producto ya existe")
	}

	producto, err := NewProducto(codigo, nombre, precio, 0)
	if err != nil {
		return err
	}

	catalogo[codigo] = producto
	return nil
}

// ConsultarProducto busca un producto mediante su código.
func ConsultarProducto(codigo string) (string, float64, error) {
	producto, existe := catalogo[codigo]

	if !existe {
		return "", 0, errors.New("producto no encontrado")
	}

	return producto.Nombre(), producto.Precio(), nil
}

// ActualizarStock establece la nueva cantidad disponible.
func ActualizarStock(codigo string, cantidad int) error {
	producto, existe := catalogo[codigo]

	if !existe {
		return errors.New("producto no encontrado")
	}

	return producto.SetStock(cantidad)
}

// Producto representa un artículo de la ferretería.
type Producto struct {
	codigo string
	nombre string
	precio float64
	stock  int
}

// NewProducto crea un producto y valida sus datos.
func NewProducto(codigo string, nombre string, precio float64, stock int) (*Producto, error) {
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

// Stock devuelve la cantidad disponible.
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
