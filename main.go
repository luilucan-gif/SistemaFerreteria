package main

import (
	"fmt"

	"sistemaferreteria/clientes"
	"sistemaferreteria/pedidos"
	"sistemaferreteria/productos"
)

// Describible define un comportamiento común.
// Producto y Pedido implementan esta interfaz.
type Describible interface {
	Descripcion() string
}

func main() {

	fmt.Println("SISTEMA DE GESTIÓN DE FERRETERÍA")
	fmt.Println("--------------------------------")

	// ==========================================
	// 1. CREACIÓN DE LOS GESTORES
	// ==========================================

	// Crear el gestor de clientes.
	gestorClientes := clientes.NewGestorClientes()

	// Crear el gestor de productos.
	gestorProductos := productos.NewGestorProductos()

	// Crear el gestor de pedidos utilizando
	// los gestores de clientes y productos.
	gestorPedidos, err := pedidos.NewGestorPedidos(
		gestorClientes,
		gestorProductos,
	)

	if err != nil {
		fmt.Println("Error al crear gestor de pedidos:", err)
		return
	}

	fmt.Println("Gestores inicializados correctamente")

	// ==========================================
	// 2. GESTIÓN DE PRODUCTOS
	// ==========================================

	fmt.Println("\n--- GESTIÓN DE PRODUCTOS ---")

	// Registrar un producto.
	err = gestorProductos.RegistrarProducto(
		"P001",
		"Martillo",
		12.50,
	)

	if err != nil {
		fmt.Println("Error al registrar producto:", err)
		return
	}

	fmt.Println("Producto registrado correctamente")

	// Actualizar las existencias.
	err = gestorProductos.ActualizarStock("P001", 10)

	if err != nil {
		fmt.Println("Error al actualizar stock:", err)
		return
	}

	fmt.Println("Stock actualizado correctamente")

	// Consultar el producto registrado.
	nombre, precio, err := gestorProductos.ConsultarProducto("P001")

	if err != nil {
		fmt.Println("Error al consultar producto:", err)
		return
	}

	fmt.Println("Producto:", nombre)
	fmt.Printf("Precio: $%.2f\n", precio)

	// Consultar los datos completos del producto.
	detalleProducto, err := gestorProductos.ConsultarDetalle("P001")

	if err != nil {
		fmt.Println("Error al consultar detalle:", err)
		return
	}

	fmt.Println("Código:", detalleProducto.Codigo)
	fmt.Println("Stock disponible:", detalleProducto.Stock)

	// ==========================================
	// 3. CÁLCULO DEL TOTAL
	// ==========================================

	fmt.Println("\n--- CÁLCULO DE COMPRA ---")

	cantidad := 2

	total, err := pedidos.CalcularTotal(precio, cantidad)

	if err != nil {
		fmt.Println("Error al calcular total:", err)
		return
	}

	fmt.Println("Cantidad comprada:", cantidad)
	fmt.Printf("Total de la compra: $%.2f\n", total)

	// ==========================================
	// 4. VALIDACIÓN DE STOCK NEGATIVO
	// ==========================================

	fmt.Println("\n--- VALIDACIÓN DE PRODUCTOS ---")

	// Intentar establecer un stock negativo.
	err = gestorProductos.ActualizarStock("P001", -5)

	if err != nil {
		fmt.Println("Validación correcta:", err)
	}

	// ==========================================
	// 5. GESTIÓN DE CLIENTES
	// ==========================================

	fmt.Println("\n--- GESTIÓN DE CLIENTES ---")

	// Registrar un cliente.
	err = gestorClientes.RegistrarCliente(
		1,
		"Ana Perez",
		"ana@ejemplo.com",
	)

	if err != nil {
		fmt.Println("Error al registrar cliente:", err)
		return
	}

	fmt.Println("Cliente registrado correctamente")

	// Consultar el cliente registrado.
	nombreCliente, correo, err := gestorClientes.ConsultarCliente(1)

	if err != nil {
		fmt.Println("Error al consultar cliente:", err)
		return
	}

	fmt.Println("Nombre:", nombreCliente)
	fmt.Println("Correo:", correo)

	// ==========================================
	// 6. VALIDACIÓN DE CLIENTES DUPLICADOS
	// ==========================================

	fmt.Println("\n--- VALIDACIÓN DE CLIENTES ---")

	// Intentar registrar un cliente con el mismo ID.
	err = gestorClientes.RegistrarCliente(
		1,
		"Otro Cliente",
		"otro@ejemplo.com",
	)

	if err != nil {
		fmt.Println("Validación correcta:", err)
	}

	// ==========================================
	// 7. GESTIÓN DE PEDIDOS
	// ==========================================

	fmt.Println("\n--- GESTIÓN DE PEDIDOS ---")

	// Crear un pedido para un cliente existente.
	err = gestorPedidos.CrearPedido(1, "P001", 2)

	if err != nil {
		fmt.Println("Error al crear pedido:", err)
		return
	}

	fmt.Println("Pedido creado correctamente")

	// Consultar el pedido registrado.
	resumenPedido, err := gestorPedidos.ConsultarPedido(1)

	if err != nil {
		fmt.Println("Error al consultar pedido:", err)
		return
	}

	fmt.Println(resumenPedido)

	// ==========================================
	// 8. VALIDACIÓN DE PEDIDOS
	// ==========================================

	fmt.Println("\n--- VALIDACIÓN DE PEDIDOS ---")

	// Intentar crear un pedido con cliente inexistente.
	err = gestorPedidos.CrearPedido(999, "P001", 2)

	if err != nil {
		fmt.Println("Validación correcta:", err)
	}

	// Intentar crear un pedido con cantidad cero.
	err = gestorPedidos.CrearPedido(1, "P001", 0)

	if err != nil {
		fmt.Println("Validación correcta:", err)
	}

	// ==========================================
	// 9. INTERFAZ Y POLIMORFISMO
	// ==========================================

	fmt.Println("\n--- INTERFAZ Y POLIMORFISMO ---")

	// Crear un producto de ejemplo.
	productoEjemplo, err := productos.NewProducto(
		"P001",
		"Martillo",
		12.50,
		10,
	)

	if err != nil {
		fmt.Println("Error al crear producto:", err)
		return
	}

	// Crear un pedido de ejemplo.
	pedidoEjemplo, err := pedidos.NewPedido(
		1,
		1,
		"P001",
		2,
		25.00,
	)

	if err != nil {
		fmt.Println("Error al crear pedido:", err)
		return
	}

	// Slice que almacena distintos tipos
	// que implementan la interfaz Describible.
	elementos := []Describible{
		productoEjemplo,
		pedidoEjemplo,
	}

	// Demostración del polimorfismo.
	for _, elemento := range elementos {
		fmt.Println(elemento.Descripcion())
	}

	fmt.Println("\nSistema ejecutado correctamente")
}
