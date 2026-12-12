package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"sistemaferreteria/api"
	"sistemaferreteria/clientes"
	"sistemaferreteria/pedidos"
	"sistemaferreteria/productos"
)

// nuevoRouter crea gestores independientes para cada prueba.
func nuevoRouter(t *testing.T) http.Handler {
	t.Helper()

	gestorClientes := clientes.NewGestorClientes()
	gestorProductos := productos.NewGestorProductos()

	gestorPedidos, err := pedidos.NewGestorPedidos(
		gestorClientes,
		gestorProductos,
	)

	if err != nil {
		t.Fatal(err)
	}

	servidorAPI := api.NewAPI(
		gestorClientes,
		gestorProductos,
		gestorPedidos,
	)

	return servidorAPI.Router()
}

// solicitarJSON envía una solicitud HTTP de prueba
// y comprueba su código de respuesta y formato JSON.
func solicitarJSON(
	t *testing.T,
	router http.Handler,
	metodo string,
	ruta string,
	cuerpo string,
	estadoEsperado int,
) map[string]any {

	t.Helper()

	solicitud := httptest.NewRequest(
		metodo,
		ruta,
		strings.NewReader(cuerpo),
	)

	if cuerpo != "" {
		solicitud.Header.Set(
			"Content-Type",
			"application/json",
		)
	}

	respuesta := httptest.NewRecorder()

	router.ServeHTTP(respuesta, solicitud)

	if respuesta.Code != estadoEsperado {
		t.Fatalf(
			"%s %s: esperado HTTP %d, recibido %d. Respuesta: %s",
			metodo,
			ruta,
			estadoEsperado,
			respuesta.Code,
			respuesta.Body.String(),
		)
	}

	if !strings.Contains(
		respuesta.Header().Get("Content-Type"),
		"application/json",
	) {
		t.Fatal("La respuesta no tiene Content-Type JSON")
	}

	var datos map[string]any

	if err := json.Unmarshal(
		respuesta.Body.Bytes(),
		&datos,
	); err != nil {
		t.Fatalf("Respuesta JSON inválida: %v", err)
	}

	return datos
}

// TestOchoServicios comprueba las ocho funcionalidades HTTP.
func TestOchoServicios(t *testing.T) {

	router := nuevoRouter(t)

	pruebas := []struct {
		nombre   string
		metodo   string
		ruta     string
		cuerpo   string
		estado   int
		campo    string
		esperado any
	}{
		{
			"01 Registrar producto",
			"POST",
			"/productos",
			`{"codigo":"P001","nombre":"Martillo","precio":12.50}`,
			201,
			"codigo",
			"P001",
		},
		{
			"02 Consultar producto",
			"GET",
			"/productos/P001",
			"",
			200,
			"nombre",
			"Martillo",
		},
		{
			"03 Actualizar stock",
			"PUT",
			"/productos/P001/stock",
			`{"cantidad":10}`,
			200,
			"cantidad",
			float64(10),
		},
		{
			"04 Registrar cliente",
			"POST",
			"/clientes",
			`{"id":1,"nombre":"Ana Perez","correo":"ana@ejemplo.com"}`,
			201,
			"id",
			float64(1),
		},
		{
			"05 Consultar cliente",
			"GET",
			"/clientes/1",
			"",
			200,
			"correo",
			"ana@ejemplo.com",
		},
		{
			"06 Crear pedido",
			"POST",
			"/pedidos",
			`{"cliente_id":1,"codigo_producto":"P001","cantidad":2}`,
			201,
			"mensaje",
			"Pedido creado correctamente",
		},
		{
			"07 Calcular total",
			"POST",
			"/pedidos/calcular",
			`{"precio":12.50,"cantidad":3}`,
			200,
			"total",
			float64(37.5),
		},
		{
			"08 Consultar pedido",
			"GET",
			"/pedidos/1",
			"",
			200,
			"total",
			float64(25),
		},
	}

	// Ejecutar los ocho servicios en orden.
	for _, prueba := range pruebas {

		t.Run(prueba.nombre, func(t *testing.T) {

			datos := solicitarJSON(
				t,
				router,
				prueba.metodo,
				prueba.ruta,
				prueba.cuerpo,
				prueba.estado,
			)

			if datos[prueba.campo] != prueba.esperado {
				t.Errorf(
					"Campo %s: esperado %v, recibido %v",
					prueba.campo,
					prueba.esperado,
					datos[prueba.campo],
				)
			}
		})
	}

	// Verificar que el stock actualizado se conserva.
	detalle := solicitarJSON(
		t,
		router,
		"GET",
		"/productos/P001",
		"",
		200,
	)

	if detalle["stock"] != float64(10) {
		t.Error("El stock no se actualizó correctamente")
	}
}

// TestErroresHTTP comprueba respuestas a datos inválidos.
func TestErroresHTTP(t *testing.T) {

	router := nuevoRouter(t)

	// Preparar un producto y un cliente válidos.
	solicitarJSON(
		t, router, "POST", "/productos",
		`{"codigo":"P001","nombre":"Martillo","precio":12.50}`,
		201,
	)

	solicitarJSON(
		t, router, "POST", "/clientes",
		`{"id":1,"nombre":"Ana Perez","correo":"ana@ejemplo.com"}`,
		201,
	)

	pruebas := []struct {
		nombre string
		metodo string
		ruta   string
		cuerpo string
		estado int
	}{
		{
			"Producto duplicado",
			"POST",
			"/productos",
			`{"codigo":"P001","nombre":"Martillo","precio":12.50}`,
			409,
		},
		{
			"Cliente duplicado",
			"POST",
			"/clientes",
			`{"id":1,"nombre":"Otro","correo":"otro@ejemplo.com"}`,
			409,
		},
		{
			"Cliente inexistente",
			"GET",
			"/clientes/999",
			"",
			404,
		},
		{
			"Stock negativo",
			"PUT",
			"/productos/P001/stock",
			`{"cantidad":-5}`,
			400,
		},
		{
			"Cantidad inválida",
			"POST",
			"/pedidos/calcular",
			`{"precio":12.50,"cantidad":0}`,
			400,
		},
		{
			"Pedido inexistente",
			"GET",
			"/pedidos/999",
			"",
			404,
		},
	}

	for _, prueba := range pruebas {

		t.Run(prueba.nombre, func(t *testing.T) {

			datos := solicitarJSON(
				t,
				router,
				prueba.metodo,
				prueba.ruta,
				prueba.cuerpo,
				prueba.estado,
			)

			if datos["error"] == nil {
				t.Error("Se esperaba un mensaje de error")
			}
		})
	}
}

// TestConcurrenciaPedidos crea 20 pedidos simultáneamente.
func TestConcurrenciaPedidos(t *testing.T) {

	router := nuevoRouter(t)

	// Registrar previamente el producto y el cliente.
	solicitarJSON(
		t, router, "POST", "/productos",
		`{"codigo":"P001","nombre":"Martillo","precio":12.50}`,
		201,
	)

	solicitarJSON(
		t, router, "POST", "/clientes",
		`{"id":1,"nombre":"Ana Perez","correo":"ana@ejemplo.com"}`,
		201,
	)

	// Crear un servidor HTTP exclusivo para la prueba.
	servidor := httptest.NewServer(router)
	defer servidor.Close()

	clienteHTTP := servidor.Client()

	const totalSolicitudes = 20

	var grupo sync.WaitGroup

	inicio := make(chan struct{})
	errores := make(chan error, totalSolicitudes)

	// Preparar 20 solicitudes concurrentes.
	for i := 0; i < totalSolicitudes; i++ {

		grupo.Add(1)

		go func() {
			defer grupo.Done()

			// Esperar para enviar todas las solicitudes juntas.
			<-inicio

			cuerpo := strings.NewReader(
				`{"cliente_id":1,"codigo_producto":"P001","cantidad":2}`,
			)

			respuesta, err := clienteHTTP.Post(
				servidor.URL+"/pedidos",
				"application/json",
				cuerpo,
			)

			if err != nil {
				errores <- err
				return
			}

			defer respuesta.Body.Close()

			if respuesta.StatusCode != http.StatusCreated {
				errores <- fmt.Errorf(
					"Se esperaba HTTP 201, recibido %d",
					respuesta.StatusCode,
				)
			}
		}()
	}

	// Iniciar las solicitudes al mismo tiempo.
	close(inicio)

	// Esperar a que finalicen.
	grupo.Wait()
	close(errores)

	for err := range errores {
		t.Error(err)
	}

	// Comprobar que se registraron 20 pedidos
	// con identificadores diferentes.
	for id := 1; id <= totalSolicitudes; id++ {

		datos := solicitarJSON(
			t,
			router,
			"GET",
			fmt.Sprintf("/pedidos/%d", id),
			"",
			200,
		)

		if datos["id"] != float64(id) {
			t.Errorf(
				"Identificador incorrecto: esperado %d",
				id,
			)
		}
	}
}
