package main

import (
	"fmt"
	"sistemaferreteria/clientes"
	"sistemaferreteria/pedidos"
	"sistemaferreteria/productos"
)

// Describible define un comportamiento común.
type Describible interface {
	Descripcion() string
}

func main() {
	fmt.Println("SISTEMA DE GESTIÓN DE FERRETERÍA")
	fmt.Println("--------------------------------")

	// Registrar un producto
	err := productos.RegistrarProducto("P001", "Martillo", 12.50)
	if err != nil {
		fmt.Println("Error al registrar:", err)
		return
	}
	fmt.Println("Producto registrado correctamente")

	// Actualizar las existencias
	err = productos.ActualizarStock("P001", 10)
	if err != nil {
		fmt.Println("Error al actualizar stock:", err)
		return
	}
	fmt.Println("Stock actualizado correctamente")

	// Consultar el producto
	nombre, precio, err := productos.ConsultarProducto("P001")
	if err != nil {
		fmt.Println("Error al consultar:", err)
		return
	}

	fmt.Println("Producto:", nombre)
	fmt.Printf("Precio: $%.2f\n", precio)

	// Calcular el total de la compra
	cantidad := 2
	total, err := pedidos.CalcularTotal(precio, cantidad)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Cantidad comprada:", cantidad)
	fmt.Printf("Total de la compra: $%.2f\n", total)

	// Comprobar que se rechaza un stock negativo
	err = productos.ActualizarStock("P001", -5)
	if err != nil {
		fmt.Println("Validación correcta:", err)
	}

	fmt.Println("\n--- GESTIÓN DE CLIENTES ---")

	// Registrar un nuevo cliente.
	err = clientes.RegistrarCliente(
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
	nombreCliente, correo, err := clientes.ConsultarCliente(1)

	if err != nil {
		fmt.Println("Error al consultar cliente:", err)
		return
	}

	fmt.Println("Nombre:", nombreCliente)
	fmt.Println("Correo:", correo)

	// Verificar que no se permitan clientes duplicados.
	err = clientes.RegistrarCliente(
		1,
		"Otro Cliente",
		"otro@ejemplo.com",
	)

	if err != nil {
		fmt.Println("Validación correcta:", err)
	}

	fmt.Println("\n--- GESTIÓN DE PEDIDOS ---")

	// Registrar un pedido para el cliente existente.
	err = pedidos.CrearPedido(1, "P001", 2)

	if err != nil {
		fmt.Println("Error al crear pedido:", err)
		return
	}

	fmt.Println("Pedido creado correctamente")

	// Consultar el pedido registrado.
	resumenPedido, err := pedidos.ConsultarPedido(1)

	if err != nil {
		fmt.Println("Error al consultar pedido:", err)
		return
	}

	fmt.Println(resumenPedido)

	// Comprobar que se rechacen clientes inexistentes.
	err = pedidos.CrearPedido(999, "P001", 2)

	if err != nil {
		fmt.Println("Validación correcta:", err)
	}

	// Comprobar que se rechacen cantidades inválidas.
	err = pedidos.CrearPedido(1, "P001", 0)

	if err != nil {
		fmt.Println("Validación correcta:", err)
	}

	fmt.Println("\n--- INTERFAZ Y POLIMORFISMO ---")

	// Crear un producto de ejemplo.
	productoEjemplo, err := productos.NewProducto(
		"P001", "Martillo", 12.50, 10,
	)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Crear un pedido de ejemplo.
	pedidoEjemplo, err := pedidos.NewPedido(
		1, 1, "P001", 2, 25.00,
	)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Slice con dos tipos que implementan Describible.
	elementos := []Describible{
		productoEjemplo,
		pedidoEjemplo,
	}

	// Demostración de polimorfismo.
	for _, elemento := range elementos {
		fmt.Println(elemento.Descripcion())
	}

}
