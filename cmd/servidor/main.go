package main

import (
	"log"
	"net/http"
	"time"

	"sistemaferreteria/api"
	"sistemaferreteria/clientes"
	"sistemaferreteria/pedidos"
	"sistemaferreteria/productos"
)

func main() {

	// ==========================================
	// 1. CREAR LOS GESTORES
	// ==========================================

	// Crear el gestor de clientes.
	gestorClientes := clientes.NewGestorClientes()

	// Crear el gestor de productos.
	gestorProductos := productos.NewGestorProductos()

	// Crear el gestor de pedidos.
	gestorPedidos, err := pedidos.NewGestorPedidos(
		gestorClientes,
		gestorProductos,
	)

	if err != nil {
		log.Fatal("Error al crear gestor de pedidos:", err)
	}

	log.Println("Gestores inicializados correctamente")

	// ==========================================
	// 2. CREAR LA API
	// ==========================================

	// Conectar los tres gestores con los servicios web.
	servidorAPI := api.NewAPI(
		gestorClientes,
		gestorProductos,
		gestorPedidos,
	)

	log.Println("API inicializada correctamente")

	// ==========================================
	// 3. CONFIGURAR EL SERVIDOR HTTP
	// ==========================================

	servidor := &http.Server{
		Addr:              ":8080",
		Handler:           servidorAPI.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ==========================================
	// 4. INICIAR EL SERVIDOR
	// ==========================================

	log.Println("--------------------------------")
	log.Println("SISTEMA DE GESTIÓN DE FERRETERÍA")
	log.Println("--------------------------------")
	log.Println("Servidor web iniciado")
	log.Println("Dirección: http://localhost:8080")
	log.Println("Servicios web disponibles: 8")
	log.Println("--------------------------------")

	// Mantener el servidor escuchando solicitudes.
	log.Fatal(servidor.ListenAndServe())
}
