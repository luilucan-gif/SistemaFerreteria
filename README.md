
# Sistema de Gestión de Comercio Electrónico para una Ferretería

## Descripción del proyecto

Este proyecto consiste en el diseño de un sistema de gestión de comercio electrónico para una ferretería, desarrollado mediante el lenguaje de programación Go (Golang).

El sistema está organizado mediante funciones y paquetes que permiten separar las responsabilidades relacionadas con productos, clientes y pedidos.

## Objetivo general

Diseñar la estructura modular de un sistema de comercio electrónico para una ferretería mediante funciones y paquetes de Go, facilitando la organización de la información y su posterior implementación.

## Alcance

En el Aprendizaje Autónomo 1 se desarrolla la estructura inicial del sistema, definiendo ocho funciones distribuidas en tres paquetes.

La implementación completa de las funcionalidades, la persistencia de datos y la interfaz web quedan fuera de esta primera etapa.

## Módulos del sistema

### 1. Productos

- RegistrarProducto
- ConsultarProducto
- ActualizarStock

### 2. Clientes

- RegistrarCliente
- ConsultarCliente

### 3. Pedidos

- CrearPedido
- CalcularTotal
- ConsultarPedido

## Estructura del proyecto

SistemaFerreteria/
- go.mod
- main.go
- README.md
- productos/
  - productos.go
- clientes/
  - clientes.go
- pedidos/
  - pedidos.go

## Tecnologías utilizadas

- Lenguaje de programación: Go (Golang)
- Editor: Visual Studio Code
- Control de versiones: Git y GitHub
- Bibliotecas estándar: fmt y errors

No se utilizan bibliotecas de terceros.

## Ejecución

Desde la carpeta principal del proyecto:

```bash
go run .
```

Para comprobar la compilación:

```bash
go build ./...
```

## Estado del desarrollo

La estructura inicial contiene ocho funciones exportadas.

Siete funciones poseen implementaciones provisionales que devuelven errores indicando que su desarrollo está pendiente.

La función CalcularTotal ya realiza el cálculo del precio por la cantidad y valida los datos ingresados.

El programa principal incluye una demostración del cálculo del total de una compra.

## Desarrollo académico

Universidad Internacional del Ecuador (UIDE)

Carrera: Ingeniería en Inteligencia Artificial

Asignatura: Programación Orientada a Objetos (Go)

Actividad: Aprendizaje Autónomo 1

Modalidad: Individual

Autor: Luis Andrés Lucas Reina
