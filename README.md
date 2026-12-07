# Sistema de Gestión de Comercio Electrónico para una Ferretería

## Aprendizaje Autónomo 2 — Programación Orientada a Objetos (Go)

**Universidad:** Universidad Internacional del Ecuador (UIDE)

**Carrera:** Ingeniería en Inteligencia Artificial

**Asignatura:** Programación Orientada a Objetos (Go)

**Estudiante:** Luis Andrés Lucas Reina

## 1. Descripción del proyecto

El presente proyecto consiste en el desarrollo de un Sistema de Gestión de Comercio Electrónico para una Ferretería, utilizando el lenguaje de programación Go (Golang).

El sistema permite realizar operaciones básicas relacionadas con productos, clientes y pedidos, aplicando conceptos de programación orientada a objetos mediante estructuras, métodos, encapsulación, manejo de errores, interfaces y polimorfismo.

Este proyecto constituye la continuación del Aprendizaje Autónomo 1, en el cual se diseñaron los módulos y se declararon ocho funcionalidades. Durante el Autónomo 2 se implementó su funcionamiento básico.

## 2. Objetivo general

Desarrollar las funcionalidades de un sistema de gestión comercial para una ferretería mediante estructuras y métodos de Go, aplicando encapsulación, estructuras de datos, manejo de errores e interfaces para organizar y procesar información de productos, clientes y pedidos.

## 3. Estructura del proyecto

El sistema está organizado en tres paquetes principales:

| Paquete | Responsabilidad |
|---|---|
| `productos` | Registro, consulta y actualización de productos |
| `clientes` | Registro y consulta de clientes |
| `pedidos` | Creación de pedidos, cálculo de totales y consultas |

**Archivos principales:**

- `main.go`: programa principal y demostración de las funcionalidades.
- `go.mod`: configuración del módulo Go.
- `productos/productos.go`: estructura y operaciones de productos.
- `clientes/clientes.go`: estructura y operaciones de clientes.
- `pedidos/pedidos.go`: estructura y operaciones de pedidos.
- `README.md`: documentación del proyecto.

## 4. Funcionalidades implementadas

| N.º | Función | Descripción |
|---|---|---|
| 1 | `RegistrarProducto` | Registra un producto nuevo en el catálogo. |
| 2 | `ConsultarProducto` | Consulta el nombre y precio de un producto. |
| 3 | `ActualizarStock` | Establece la cantidad disponible de un producto. |
| 4 | `RegistrarCliente` | Registra la información de un cliente. |
| 5 | `ConsultarCliente` | Consulta el nombre y correo electrónico de un cliente. |
| 6 | `CrearPedido` | Registra un pedido asociado a un cliente y un producto existentes. |
| 7 | `CalcularTotal` | Calcula el valor total de una compra. |
| 8 | `ConsultarPedido` | Recupera la información de un pedido registrado. |

Las ocho funciones cuentan con implementaciones básicas y fueron comprobadas mediante la ejecución del programa principal.

## 5. Decisiones de diseño

### 5.1. Utilización de estructuras (structs)

Se utilizaron las estructuras `Producto`, `Cliente` y `Pedido` para representar las entidades principales del sistema.

Cada estructura agrupa los datos necesarios para cumplir una responsabilidad específica. Esta decisión permite mantener el código organizado y facilita futuras modificaciones.

### 5.2. Constructores y métodos

Se implementaron los constructores `NewProducto`, `NewCliente` y `NewPedido` para crear entidades y validar sus datos iniciales.

Los métodos permiten consultar y modificar información perteneciente a cada estructura.

### 5.3. Encapsulación

Se aplicó encapsulación mediante campos no exportados, escritos en minúsculas, que no pueden accederse directamente desde otros paquetes.

Para consultar información se utilizan getters, mientras que los setters permiten modificar determinados campos después de validar los valores recibidos.

Se emplearon receptores puntero en los métodos que modifican información para actualizar el objeto original.

### 5.4. Estructuras de datos: maps y slices

Se utilizaron `maps` para almacenar productos, clientes y pedidos mediante claves únicas.

Elegí esta estructura porque permite realizar búsquedas por código o identificador sin recorrer secuencialmente todos los registros.

Como limitación, los mapas no mantienen un orden fijo de recorrido y actualmente los datos se almacenan únicamente en memoria.

También se utilizó un `slice` de tipo `[]Describible`, que permite agrupar elementos de diferentes estructuras que implementan la misma interfaz.

### 5.5. Manejo de errores

Se implementaron validaciones para controlar situaciones como:

- Productos y clientes duplicados.
- Identificadores inválidos.
- Precios y existencias negativos.
- Cantidades de compra no válidas.
- Búsquedas de registros inexistentes.

Se utilizaron `errors.New` para generar errores y `fmt.Errorf` para incorporar información adicional y conservar errores originales mediante `%w`.

### 5.6. Interfaces y polimorfismo

Se creó la interfaz `Describible`, que declara el método `Descripcion() string`.

Las estructuras `Producto` y `Pedido` implementan este método, pero generan resultados diferentes.

Mediante un `slice` y un ciclo `for`, el programa recorre los elementos y ejecuta sus respectivos métodos `Descripcion()`.

Esta implementación demuestra el polimorfismo en Go, ya que diferentes estructuras pueden utilizarse mediante una misma interfaz.

## 6. Ejecución y verificación

Para comprobar el funcionamiento del sistema se utilizaron los siguientes comandos desde la carpeta principal:

**Compilación:**

`go build ./...`

**Análisis estático:**

`go vet ./...`

**Ejecución del programa:**

`go run .`

Los comandos de compilación y análisis finalizaron sin errores.

Durante la ejecución se comprobaron el registro y consulta de productos y clientes, la creación y consulta de pedidos, el cálculo de compras, las validaciones y el uso de interfaces.

**Ejemplo de resultado:**

- Producto: Martillo
- Código: P001
- Precio: $12.50
- Cantidad: 2
- Total de la compra: $25.00

También se comprobaron errores como el registro de clientes duplicados y el ingreso de existencias negativas.

## 7. Limitaciones y mejoras futuras

Actualmente, el sistema funciona mediante una aplicación de consola y almacena la información temporalmente en memoria.

Los pedidos todavía no verifican ni descuentan automáticamente las existencias del inventario. Tampoco se ha implementado una base de datos ni una interfaz web.

Como mejoras futuras se propone incorporar persistencia de datos, control completo de inventario, autenticación y una interfaz para gestionar las operaciones comerciales.

## 8. Conclusiones

El desarrollo del Aprendizaje Autónomo 2 permitió aplicar los fundamentos de programación orientada a objetos en Go mediante estructuras, constructores, métodos y encapsulación.

La implementación de las ocho funcionalidades representa un avance significativo respecto al Aprendizaje Autónomo 1.

Además, el manejo de errores y la utilización de interfaces permitieron comprender la importancia de desarrollar código organizado, reutilizable y preparado para futuras ampliaciones.

Finalmente, las pruebas de compilación y ejecución permitieron verificar el funcionamiento básico del sistema y detectar situaciones inválidas mediante las validaciones implementadas.
