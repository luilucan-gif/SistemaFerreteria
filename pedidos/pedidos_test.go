package pedidos_test

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"sistemaferreteria/clientes"
	"sistemaferreteria/pedidos"
	"sistemaferreteria/productos"
)

// ==========================================
// FUNCIÓN AUXILIAR PARA LAS PRUEBAS
// ==========================================

// Prepara los gestores y registra los datos
// necesarios para crear pedidos.
func prepararGestorPedidos(t *testing.T) *pedidos.GestorPedidos {
	t.Helper()

	gestorClientes := clientes.NewGestorClientes()
	gestorProductos := productos.NewGestorProductos()

	err := gestorClientes.RegistrarCliente(
		1,
		"Ana Perez",
		"ana@ejemplo.com",
	)

	if err != nil {
		t.Fatal(err)
	}

	err = gestorProductos.RegistrarProducto(
		"P001",
		"Martillo",
		12.50,
	)

	if err != nil {
		t.Fatal(err)
	}

	err = gestorProductos.ActualizarStock("P001", 100)

	if err != nil {
		t.Fatal(err)
	}

	gestorPedidos, err := pedidos.NewGestorPedidos(
		gestorClientes,
		gestorProductos,
	)

	if err != nil {
		t.Fatal(err)
	}

	return gestorPedidos
}

// ==========================================
// PRUEBA 1: CONSTRUCTOR DE PEDIDOS
// ==========================================

func TestConstructorPedido(t *testing.T) {

	pedido, err := pedidos.NewPedido(
		1,
		1,
		"P001",
		2,
		25,
	)

	if err != nil {
		t.Fatalf("Error al crear pedido: %v", err)
	}

	if pedido.ID() != 1 {
		t.Error("El ID del pedido es incorrecto")
	}

	if pedido.Total() != 25 {
		t.Error("El total del pedido es incorrecto")
	}

	if !strings.Contains(pedido.Descripcion(), "P001") {
		t.Error("La descripción no contiene el producto")
	}

	// Verificar las validaciones del constructor.
	casosInvalidos := []struct {
		nombre         string
		id             int
		clienteID      int
		codigoProducto string
		cantidad       int
		total          float64
	}{
		{"ID negativo", -1, 1, "P001", 2, 25},
		{"Cliente inválido", 1, 0, "P001", 2, 25},
		{"Producto vacío", 1, 1, "", 2, 25},
		{"Cantidad cero", 1, 1, "P001", 0, 25},
		{"Total negativo", 1, 1, "P001", 2, -25},
	}

	for _, caso := range casosInvalidos {

		t.Run(caso.nombre, func(t *testing.T) {

			_, err := pedidos.NewPedido(
				caso.id,
				caso.clienteID,
				caso.codigoProducto,
				caso.cantidad,
				caso.total,
			)

			if err == nil {
				t.Error("Se esperaba un error de validación")
			}
		})
	}
}

// ==========================================
// PRUEBA 2: CÁLCULO DEL TOTAL
// ==========================================

func TestCalcularTotal(t *testing.T) {

	total, err := pedidos.CalcularTotal(12.50, 2)

	if err != nil {
		t.Fatalf("Error al calcular el total: %v", err)
	}

	if total != 25 {
		t.Errorf(
			"Total incorrecto: esperado 25, recibido %.2f",
			total,
		)
	}

	// Cantidad inválida.
	_, err = pedidos.CalcularTotal(12.50, 0)

	if !errors.Is(err, pedidos.ErrDatosInvalidos) {
		t.Error("Se esperaba error por cantidad cero")
	}

	// Precio inválido.
	_, err = pedidos.CalcularTotal(-12.50, 2)

	if !errors.Is(err, pedidos.ErrDatosInvalidos) {
		t.Error("Se esperaba error por precio negativo")
	}
}

// ==========================================
// PRUEBA 3: GESTOR DE PEDIDOS
// ==========================================

func TestGestorPedidos(t *testing.T) {

	gestor := prepararGestorPedidos(t)

	// Crear un pedido válido.
	err := gestor.CrearPedido(
		1,
		"P001",
		2,
	)

	if err != nil {
		t.Fatalf("Error al crear pedido: %v", err)
	}

	// Consultar los detalles del pedido.
	detalle, err := gestor.ConsultarDetalle(1)

	if err != nil {
		t.Fatalf("Error al consultar pedido: %v", err)
	}

	if detalle.ID != 1 {
		t.Error("El ID del pedido es incorrecto")
	}

	if detalle.ClienteID != 1 {
		t.Error("El ID del cliente es incorrecto")
	}

	if detalle.CodigoProducto != "P001" {
		t.Error("El código del producto es incorrecto")
	}

	if detalle.Cantidad != 2 {
		t.Error("La cantidad del pedido es incorrecta")
	}

	if detalle.Total != 25 {
		t.Error("El total del pedido es incorrecto")
	}

	// Comprobar la descripción del pedido.
	descripcion, err := gestor.ConsultarPedido(1)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(descripcion, "P001") {
		t.Error("La descripción del pedido es incorrecta")
	}

	// Consultar un pedido inexistente.
	_, err = gestor.ConsultarDetalle(999)

	if !errors.Is(err, pedidos.ErrPedidoNoEncontrado) {
		t.Error("Se esperaba error por pedido inexistente")
	}

	// Crear un pedido con cliente inexistente.
	err = gestor.CrearPedido(999, "P001", 2)

	if !errors.Is(err, clientes.ErrClienteNoEncontrado) {
		t.Error("Se esperaba error por cliente inexistente")
	}

	// Crear un pedido con producto inexistente.
	err = gestor.CrearPedido(1, "P999", 2)

	if !errors.Is(err, productos.ErrProductoNoEncontrado) {
		t.Error("Se esperaba error por producto inexistente")
	}

	// Crear un pedido con cantidad inválida.
	err = gestor.CrearPedido(1, "P001", 0)

	if !errors.Is(err, pedidos.ErrDatosInvalidos) {
		t.Error("Se esperaba error por cantidad inválida")
	}
}

// ==========================================
// PRUEBA 4: CONCURRENCIA DE PEDIDOS
// ==========================================

func TestConcurrenciaPedidos(t *testing.T) {

	gestor := prepararGestorPedidos(t)

	const totalPedidos = 20

	var grupo sync.WaitGroup

	errores := make(chan error, totalPedidos)

	// Canal para iniciar las operaciones juntas.
	inicio := make(chan struct{})

	// Crear 20 pedidos simultáneamente.
	for i := 0; i < totalPedidos; i++ {

		grupo.Add(1)

		go func() {
			defer grupo.Done()

			// Esperar la señal de inicio.
			<-inicio

			err := gestor.CrearPedido(
				1,
				"P001",
				2,
			)

			if err != nil {
				errores <- err
			}
		}()
	}

	// Dar inicio a todas las operaciones.
	close(inicio)

	// Esperar a que terminen.
	grupo.Wait()

	close(errores)

	for err := range errores {
		t.Error(err)
	}

	// Comprobar que existan los 20 pedidos.
	for id := 1; id <= totalPedidos; id++ {

		detalle, err := gestor.ConsultarDetalle(id)

		if err != nil {
			t.Errorf(
				"No se encontró el pedido %d: %v",
				id,
				err,
			)

			continue
		}

		if detalle.ID != id {
			t.Errorf(
				"ID incorrecto: esperado %d, recibido %d",
				id,
				detalle.ID,
			)
		}

		if detalle.Total != 25 {
			t.Errorf(
				"El total del pedido %d es incorrecto",
				id,
			)
		}
	}

	// Comprobar que el siguiente pedido
	// reciba el identificador 21.
	err := gestor.CrearPedido(1, "P001", 2)

	if err != nil {
		t.Fatal(err)
	}

	_, err = gestor.ConsultarDetalle(21)

	if err != nil {
		t.Error("No se generó correctamente el pedido 21")
	}
}
