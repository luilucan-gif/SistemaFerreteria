package productos_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"sistemaferreteria/productos"
)

// ==========================================
// PRUEBA 1: CONSTRUCTOR DE PRODUCTOS
// ==========================================

func TestConstructorProducto(t *testing.T) {

	producto, err := productos.NewProducto(
		"P001",
		"Martillo",
		12.50,
		10,
	)

	if err != nil {
		t.Fatalf("Error al crear producto: %v", err)
	}

	// Comprobar los datos del producto.
	if producto.Codigo() != "P001" {
		t.Error("Código incorrecto")
	}

	if producto.Nombre() != "Martillo" {
		t.Error("Nombre incorrecto")
	}

	if producto.Precio() != 12.50 {
		t.Error("Precio incorrecto")
	}

	if producto.Stock() != 10 {
		t.Error("Stock incorrecto")
	}

	// Validar que no se permita un código vacío.
	if _, err := productos.NewProducto(
		"",
		"Martillo",
		12.50,
		10,
	); err == nil {
		t.Error("Se esperaba error por código vacío")
	}

	// Validar que no se permita un nombre vacío.
	if _, err := productos.NewProducto(
		"P002",
		"",
		12.50,
		10,
	); err == nil {
		t.Error("Se esperaba error por nombre vacío")
	}

	// Validar que no se permita un precio negativo.
	if _, err := productos.NewProducto(
		"P003",
		"Taladro",
		-5,
		10,
	); err == nil {
		t.Error("Se esperaba error por precio negativo")
	}

	// Validar que no se permita un stock negativo.
	if _, err := productos.NewProducto(
		"P004",
		"Destornillador",
		5,
		-10,
	); err == nil {
		t.Error("Se esperaba error por stock negativo")
	}
}

// ==========================================
// PRUEBA 2: GESTOR DE PRODUCTOS
// ==========================================

func TestGestorProductos(t *testing.T) {

	gestor := productos.NewGestorProductos()

	// Registrar un producto.
	err := gestor.RegistrarProducto(
		"P001",
		"Martillo",
		12.50,
	)

	if err != nil {
		t.Fatalf("Error al registrar producto: %v", err)
	}

	// Consultar el producto registrado.
	nombre, precio, err := gestor.ConsultarProducto("P001")

	if err != nil {
		t.Fatalf("Error al consultar producto: %v", err)
	}

	if nombre != "Martillo" {
		t.Error("Nombre del producto incorrecto")
	}

	if precio != 12.50 {
		t.Error("Precio del producto incorrecto")
	}

	// Verificar que el stock inicial sea cero.
	detalle, err := gestor.ConsultarDetalle("P001")

	if err != nil {
		t.Fatal(err)
	}

	if detalle.Stock != 0 {
		t.Error("El stock inicial debería ser cero")
	}

	// Intentar registrar un producto duplicado.
	err = gestor.RegistrarProducto(
		"P001",
		"Otro Martillo",
		20,
	)

	if !errors.Is(err, productos.ErrProductoExistente) {
		t.Error("Se esperaba un error por producto duplicado")
	}

	// Intentar consultar un producto inexistente.
	_, _, err = gestor.ConsultarProducto("P999")

	if !errors.Is(err, productos.ErrProductoNoEncontrado) {
		t.Error("Se esperaba un error por producto inexistente")
	}
}

// ==========================================
// PRUEBA 3: GETTERS, SETTERS Y STOCK
// ==========================================

func TestModificacionProducto(t *testing.T) {

	producto, err := productos.NewProducto(
		"P001",
		"Martillo",
		12.50,
		10,
	)

	if err != nil {
		t.Fatal(err)
	}

	// Actualizar el precio.
	err = producto.SetPrecio(15.75)

	if err != nil {
		t.Fatal(err)
	}

	if producto.Precio() != 15.75 {
		t.Error("No se actualizó correctamente el precio")
	}

	// Actualizar el stock.
	err = producto.SetStock(25)

	if err != nil {
		t.Fatal(err)
	}

	if producto.Stock() != 25 {
		t.Error("No se actualizó correctamente el stock")
	}

	// Rechazar precio negativo.
	if err := producto.SetPrecio(-10); err == nil {
		t.Error("Se esperaba error por precio negativo")
	}

	// Rechazar stock negativo.
	if err := producto.SetStock(-5); err == nil {
		t.Error("Se esperaba error por stock negativo")
	}

	// Comprobar que los datos válidos se mantienen.
	if producto.Precio() != 15.75 {
		t.Error("El precio cambió después de un error")
	}

	if producto.Stock() != 25 {
		t.Error("El stock cambió después de un error")
	}

	// Probar la actualización mediante el gestor.
	gestor := productos.NewGestorProductos()

	err = gestor.RegistrarProducto(
		"P002",
		"Taladro",
		50,
	)

	if err != nil {
		t.Fatal(err)
	}

	err = gestor.ActualizarStock("P002", 30)

	if err != nil {
		t.Fatal(err)
	}

	detalle, err := gestor.ConsultarDetalle("P002")

	if err != nil {
		t.Fatal(err)
	}

	if detalle.Stock != 30 {
		t.Error("El gestor no actualizó correctamente el stock")
	}

	// Producto inexistente.
	err = gestor.ActualizarStock("P999", 5)

	if !errors.Is(err, productos.ErrProductoNoEncontrado) {
		t.Error("Se esperaba error por producto inexistente")
	}
}

// ==========================================
// PRUEBA 4: CONCURRENCIA DE PRODUCTOS
// ==========================================

func TestConcurrenciaProductos(t *testing.T) {

	gestor := productos.NewGestorProductos()

	const totalProductos = 20

	var grupo sync.WaitGroup

	errores := make(chan error, totalProductos)

	// Registrar 20 productos simultáneamente.
	for i := 1; i <= totalProductos; i++ {

		grupo.Add(1)

		go func(numero int) {
			defer grupo.Done()

			codigo := fmt.Sprintf("P%03d", numero)
			nombre := fmt.Sprintf("Producto %d", numero)

			err := gestor.RegistrarProducto(
				codigo,
				nombre,
				float64(numero)*10,
			)

			if err != nil {
				errores <- err
			}
		}(i)
	}

	// Esperar a que terminen todas las goroutines.
	grupo.Wait()
	close(errores)

	for err := range errores {
		t.Error(err)
	}

	// Verificar que los 20 productos existen.
	for i := 1; i <= totalProductos; i++ {

		codigo := fmt.Sprintf("P%03d", i)

		_, _, err := gestor.ConsultarProducto(codigo)

		if err != nil {
			t.Errorf(
				"No se encontró el producto %s: %v",
				codigo,
				err,
			)
		}
	}

	// Comprobar lecturas y actualizaciones simultáneas.
	var operaciones sync.WaitGroup

	for i := 1; i <= totalProductos; i++ {

		operaciones.Add(2)

		go func(numero int) {
			defer operaciones.Done()

			if err := gestor.ActualizarStock(
				"P001",
				numero,
			); err != nil {
				t.Errorf("Error al actualizar stock: %v", err)
			}
		}(i)

		go func() {
			defer operaciones.Done()

			_, err := gestor.ConsultarDetalle("P001")

			if err != nil {
				t.Errorf("Error en consulta concurrente: %v", err)
			}
		}()
	}

	operaciones.Wait()

	// El stock final debe ser válido.
	detalle, err := gestor.ConsultarDetalle("P001")

	if err != nil {
		t.Fatal(err)
	}

	if detalle.Stock < 1 || detalle.Stock > totalProductos {
		t.Errorf(
			"Stock final inesperado: %d",
			detalle.Stock,
		)
	}
}
