package main

import (
	"fmt"
	"sistemaferreteria/pedidos"
)

func main() {
	fmt.Println("SISTEMA DE GESTIÓN DE FERRETERÍA")
	fmt.Println("-------------------------------")

	precio := 12.50
	cantidad := 2

	total, err := pedidos.CalcularTotal(precio, cantidad)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Precio unitario: $", precio)
	fmt.Println("Cantidad:", cantidad)
	fmt.Printf("Total de la compra: $%.2f\n", total)
}
