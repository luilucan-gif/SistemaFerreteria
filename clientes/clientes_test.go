package clientes_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"sistemaferreteria/clientes"
)

// PRUEBA 1: Verificar el constructor y sus validaciones.
func TestConstructorCliente(t *testing.T) {

	cliente, err := clientes.NewCliente(
		1,
		"Ana Perez",
		"ana@ejemplo.com",
	)

	if err != nil {
		t.Fatalf("Error al crear cliente: %v", err)
	}

	if cliente.ID() != 1 {
		t.Error("El ID del cliente es incorrecto")
	}

	if cliente.Nombre() != "Ana Perez" {
		t.Error("El nombre del cliente es incorrecto")
	}

	if cliente.Correo() != "ana@ejemplo.com" {
		t.Error("El correo del cliente es incorrecto")
	}

	// Verificar que no se permita un ID negativo.
	if _, err := clientes.NewCliente(
		-1,
		"Ana",
		"ana@ejemplo.com",
	); err == nil {
		t.Error("Se esperaba un error por ID negativo")
	}

	// Verificar que no se permita un nombre vacío.
	if _, err := clientes.NewCliente(
		2,
		"  ",
		"ana@ejemplo.com",
	); err == nil {
		t.Error("Se esperaba un error por nombre vacío")
	}

	// Verificar que el correo contenga @.
	if _, err := clientes.NewCliente(
		3,
		"Ana",
		"correo_invalido",
	); err == nil {
		t.Error("Se esperaba un error por correo inválido")
	}
}

// PRUEBA 2: Registrar y consultar clientes.
func TestGestorClientes(t *testing.T) {

	gestor := clientes.NewGestorClientes()

	err := gestor.RegistrarCliente(
		1,
		"Ana Perez",
		"ana@ejemplo.com",
	)

	if err != nil {
		t.Fatalf("No se pudo registrar el cliente: %v", err)
	}

	nombre, correo, err := gestor.ConsultarCliente(1)

	if err != nil {
		t.Fatalf("No se pudo consultar el cliente: %v", err)
	}

	if nombre != "Ana Perez" {
		t.Error("El nombre consultado es incorrecto")
	}

	if correo != "ana@ejemplo.com" {
		t.Error("El correo consultado es incorrecto")
	}

	// Intentar registrar un cliente duplicado.
	err = gestor.RegistrarCliente(
		1,
		"Otra Persona",
		"otro@ejemplo.com",
	)

	if !errors.Is(err, clientes.ErrClienteExistente) {
		t.Error("Se esperaba un error por cliente duplicado")
	}

	// Consultar un cliente inexistente.
	_, _, err = gestor.ConsultarCliente(999)

	if !errors.Is(err, clientes.ErrClienteNoEncontrado) {
		t.Error("Se esperaba un error por cliente inexistente")
	}
}

// PRUEBA 3: Verificar los setters.
func TestModificacionCliente(t *testing.T) {

	cliente, err := clientes.NewCliente(
		1,
		"Ana Perez",
		"ana@ejemplo.com",
	)

	if err != nil {
		t.Fatal(err)
	}

	err = cliente.SetNombre("Ana Lucia")

	if err != nil {
		t.Fatal(err)
	}

	if cliente.Nombre() != "Ana Lucia" {
		t.Error("No se actualizó el nombre")
	}

	err = cliente.SetCorreo("analucia@ejemplo.com")

	if err != nil {
		t.Fatal(err)
	}

	if cliente.Correo() != "analucia@ejemplo.com" {
		t.Error("No se actualizó el correo")
	}

	// Comprobar que se rechace un nombre vacío.
	if err := cliente.SetNombre(""); err == nil {
		t.Error("Se esperaba un error por nombre vacío")
	}

	// Comprobar que se rechace un correo inválido.
	if err := cliente.SetCorreo("correo_invalido"); err == nil {
		t.Error("Se esperaba un error por correo inválido")
	}
}

// PRUEBA 4: Registrar 20 clientes simultáneamente.
func TestConcurrenciaClientes(t *testing.T) {

	gestor := clientes.NewGestorClientes()

	const totalClientes = 20

	var grupo sync.WaitGroup

	errores := make(chan error, totalClientes)

	for id := 1; id <= totalClientes; id++ {

		grupo.Add(1)

		go func(id int) {
			defer grupo.Done()

			nombre := fmt.Sprintf("Cliente %d", id)
			correo := fmt.Sprintf(
				"cliente%d@ejemplo.com",
				id,
			)

			err := gestor.RegistrarCliente(
				id,
				nombre,
				correo,
			)

			if err != nil {
				errores <- err
			}
		}(id)
	}

	grupo.Wait()
	close(errores)

	for err := range errores {
		t.Error(err)
	}

	// Comprobar que todos los clientes se registraron.
	for id := 1; id <= totalClientes; id++ {

		_, _, err := gestor.ConsultarCliente(id)

		if err != nil {
			t.Errorf(
				"No se encontró el cliente %d: %v",
				id,
				err,
			)
		}
	}
}
