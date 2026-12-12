# Sistema de Gestión de Comercio Electrónico para una Ferretería

## 1. Información académica

**Estudiante:** Luis Andrés Lucas Reina

**Universidad:** Universidad Internacional del Ecuador (UIDE)

**Carrera:** Ingeniería en Inteligencia Artificial

**Asignatura:** Programación Orientada a Objetos (Go)

**Actividad:** Evaluación en Contacto con el Docente - Generación de Servicios Web del Sistema

**Modalidad:** Individual

**Fecha:** 13 de diciembre de 2026

---

## 2. Descripción del proyecto

SistemaFerreteria es una aplicación desarrollada en Go (Golang) que permite administrar productos, clientes y pedidos de una ferretería.

El proyecto implementa servicios web HTTP que reciben y responden información en formato JSON.

Su arquitectura está organizada en paquetes independientes y aplica conceptos de Programación Orientada a Objetos, como encapsulación, estructuras, métodos, interfaces, polimorfismo y manejo de errores.

También incorpora mecanismos de sincronización para atender solicitudes concurrentes de manera segura.

---

## 3. Objetivo general

Desarrollar una aplicación web para la gestión de productos, clientes y pedidos de una ferretería, utilizando el lenguaje Go, servicios HTTP, intercambio de información JSON y mecanismos de concurrencia.

## 4. Objetivos específicos

- Implementar al menos ocho servicios web HTTP.
- Administrar productos, clientes y pedidos mediante gestores independientes.
- Aplicar encapsulación utilizando atributos privados, getters y setters.
- Implementar validaciones y manejo de errores.
- Utilizar interfaces para demostrar polimorfismo.
- Proteger los datos compartidos mediante sync.RWMutex.
- Implementar pruebas unitarias, HTTP y de concurrencia.
- Verificar el funcionamiento del sistema mediante el detector de condiciones de carrera de Go.

---

## 5. Tecnologías utilizadas

- Go (Golang).
- Visual Studio Code.
- Git y GitHub.
- HTTP y JSON.
- Biblioteca estándar net/http.
- Biblioteca encoding/json.
- Biblioteca sync.
- Biblioteca net/http/httptest.
- Paquete testing de Go.
- MSYS2 y GCC para las pruebas con el detector de carreras.

---

## 6. Estructura del proyecto

```text
SistemaFerreteria/
│
├── api/
│   ├── handlers.go
│   └── handlers_test.go
│
├── clientes/
│   ├── clientes.go
│   └── clientes_test.go
│
├── productos/
│   ├── productos.go
│   └── productos_test.go
│
├── pedidos/
│   ├── pedidos.go
│   └── pedidos_test.go
│
├── cmd/
│   └── servidor/
│       └── main.go
│
├── main.go
├── go.mod
└── README.md
```

### Descripción de los módulos

**clientes:** administra el registro y la consulta de clientes.

**productos:** administra el catálogo, los precios y las existencias de productos.

**pedidos:** permite crear pedidos, consultar sus detalles y calcular importes.

**api:** contiene los servicios HTTP que reciben solicitudes y generan respuestas JSON.

**cmd/servidor:** contiene el programa encargado de iniciar el servidor web.

---

## 7. Servicios web implementados

El sistema cuenta con ocho servicios principales:

| N.º | Método | Ruta | Funcionalidad |
|---|---|---|---|
| 1 | POST | /productos | Registrar un producto |
| 2 | GET | /productos/{codigo} | Consultar un producto |
| 3 | PUT | /productos/{codigo}/stock | Actualizar existencias |
| 4 | POST | /clientes | Registrar un cliente |
| 5 | GET | /clientes/{id} | Consultar un cliente |
| 6 | POST | /pedidos | Crear un pedido |
| 7 | POST | /pedidos/calcular | Calcular el total de una compra |
| 8 | GET | /pedidos/{id} | Consultar un pedido |

Adicionalmente, se implementó:

**GET /salud:** permite verificar que el servidor se encuentra funcionando.

---

## 8. Ejecución del sistema

### Requisitos

- Tener Go instalado.
- Tener acceso a una terminal.
- Ubicarse en la carpeta principal del proyecto.

### Iniciar el servidor web

Ejecutar:

```powershell
go run ./cmd/servidor
```

El servidor se inicia en:

http://localhost:8080

### Comprobar el funcionamiento

Abrir en el navegador:

http://localhost:8080/salud

El servidor responderá con información JSON indicando su estado.

### Ejecutar la demostración de consola

El proyecto también conserva un programa principal para demostrar las operaciones de los gestores y el polimorfismo:

```powershell
go run .
```

Este programa es independiente del servidor web.

---

## 9. Ejemplos de solicitudes JSON

### Registrar un producto

**POST /productos**

```json
{
  "codigo": "P001",
  "nombre": "Martillo",
  "precio": 12.50
}
```

### Actualizar el stock

**PUT /productos/P001/stock**

```json
{
  "cantidad": 10
}
```

### Registrar un cliente

**POST /clientes**

```json
{
  "id": 1,
  "nombre": "Ana Perez",
  "correo": "ana@ejemplo.com"
}
```

### Crear un pedido

**POST /pedidos**

```json
{
  "cliente_id": 1,
  "codigo_producto": "P001",
  "cantidad": 2
}
```

### Calcular el total

**POST /pedidos/calcular**

```json
{
  "precio": 12.50,
  "cantidad": 3
}
```

Respuesta esperada:

```json
{
  "total": 37.5
}
```

### Consultar un pedido

**GET /pedidos/1**

Ejemplo de respuesta:

```json
{
  "id": 1,
  "cliente_id": 1,
  "codigo_producto": "P001",
  "cantidad": 2,
  "total": 25
}
```

---

## 10. Programación Orientada a Objetos

El sistema utiliza estructuras para representar clientes, productos y pedidos.

### Encapsulación

Los atributos internos se mantienen privados mediante identificadores que comienzan con minúscula.

El acceso controlado se realiza mediante métodos getters y setters.

### Constructores

Se implementaron funciones constructoras que verifican la validez de los datos antes de crear las entidades.

### Interfaces y polimorfismo

Se utiliza la interfaz Describible, implementada por las estructuras Producto y Pedido mediante el método Descripcion().

Esto permite utilizar diferentes tipos de entidades a través de una misma interfaz.

### Manejo de errores

Las operaciones validan los datos y devuelven errores cuando corresponde.

Los servicios HTTP utilizan códigos de respuesta apropiados, entre ellos:

- 200: operación o consulta exitosa.
- 201: registro creado correctamente.
- 400: datos inválidos.
- 404: recurso no encontrado.
- 409: registro duplicado.

---

## 11. Concurrencia

Los gestores utilizan sync.RWMutex para proteger el acceso a sus estructuras de datos compartidas.

Se implementaron pruebas que realizan operaciones simultáneas sobre clientes, productos y pedidos.

La prueba de concurrencia de pedidos ejecuta 20 solicitudes simultáneas y verifica que los pedidos registrados tengan identificadores únicos.

También se utilizó el detector de condiciones de carrera de Go para comprobar el comportamiento concurrente durante las pruebas.

---

## 12. Pruebas automatizadas

El proyecto contiene archivos de prueba para:

- Servicios web HTTP.
- Validaciones y manejo de errores.
- Constructores.
- Getters y setters.
- Gestores de clientes.
- Gestores de productos.
- Gestores de pedidos.
- Operaciones concurrentes.

### Ejecutar todas las pruebas

Desde la carpeta principal del proyecto:

```powershell
go test ./... -v
```

### Ejecutar el detector de condiciones de carrera

```powershell
go test -race ./... -v
```

En Windows, esta última prueba requiere CGO y un compilador de C compatible.

### Analizar y compilar el proyecto

```powershell
go vet ./...
```

```powershell
go build ./...
```

Durante el desarrollo se ejecutaron satisfactoriamente las pruebas automatizadas y las comprobaciones de compilación.

---

## 13. Decisiones técnicas

Se seleccionó Go por su compatibilidad con servicios HTTP, su tipado estático y sus mecanismos de concurrencia.

Se utilizaron paquetes independientes para separar las responsabilidades de clientes, productos y pedidos.

Los gestores centralizan las operaciones sobre los datos y facilitan la encapsulación.

Se empleó JSON como formato de intercambio de información entre los clientes HTTP y el servidor.

Se utilizaron mutex para proteger las estructuras de datos compartidas.

También se implementaron pruebas automatizadas para verificar el comportamiento de los componentes y detectar errores.

---

## 14. Alcance y limitaciones

El sistema permite registrar y consultar productos, administrar clientes, crear pedidos y calcular importes.

Actualmente, la información se almacena en memoria.

Por esta razón, los datos se pierden al reiniciar el servidor.

El proyecto no incluye una base de datos persistente, autenticación de usuarios ni procesamiento de pagos.

La creación de pedidos tampoco descuenta automáticamente el inventario.

Estas funcionalidades podrían incorporarse en futuras versiones.

---

## 15. Resultados y conclusiones

Se desarrolló una aplicación web modular con ocho servicios HTTP que intercambian información mediante JSON.

Las pruebas permitieron comprobar el registro y la consulta de datos, las validaciones, el manejo de errores y las operaciones concurrentes.

El uso de estructuras, métodos, interfaces y encapsulación permitió aplicar los conceptos de Programación Orientada a Objetos estudiados durante la asignatura.

La implementación de sync.RWMutex permitió organizar el acceso concurrente a los datos compartidos.

El desarrollo permitió fortalecer los conocimientos sobre Go, servicios web, pruebas automatizadas y concurrencia.

Como mejora futura se propone implementar persistencia mediante una base de datos y ampliar las funcionalidades comerciales del sistema.

---

## 16. Autor

**Luis Andrés Lucas Reina**

Estudiante de Ingeniería en Inteligencia Artificial.

Universidad Internacional del Ecuador (UIDE).

Proyecto académico desarrollado para la asignatura Programación Orientada a Objetos (Go).
