# go-loadbalancer

**Balanceador de carga L7 y proxy reverso escrito en Go** — proyecto construido desde cero para practicar backend, redes e infraestructura.

[![CI](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml/badge.svg)](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml)

**Estado:** MVP funcional con un único backend y CI configurado.  
**Objetivo:** evolucionar hacia un balanceador con múltiples backends, health checks y algoritmos de selección.

---

## Qué es

`go-loadbalancer` es un servidor HTTP compuesto por dos piezas independientes:

- Un **backend** sencillo que responde indicando el puerto en el que se está ejecutando.
- Un **proxy reverso** que escucha en el puerto `8080` y reenvía las solicitudes al backend.

El proyecto forma parte de una implementación gradual de un balanceador de cargas. Por ahora el proxy envía todo el tráfico a un único backend fijo (`http://localhost:8081`).

---

## Arquitectura

```text
Cliente
  |
  | http://localhost:8080
  v
Load balancer (proxy reverso)
  |
  | http://localhost:8081
  v
Backend (servidor HTTP)
```

- `backend/main.go`: servidor HTTP basado en `net/http` y `ServeMux` con ruta `GET /`. Escucha en el puerto definido por la variable de entorno `PORT` (o `8080` por defecto).
- `loadbalancer/main.go`: proxy reverso basado en `httputil.NewSingleHostReverseProxy`. Escucha en `8080` y reenvía las solicitudes a `http://localhost:8081`.

> **Nota sobre puertos:** como el balanceador usa el puerto `8080`, el backend debe arrancarse con `PORT=8081` para evitar conflictos.

---

## Requisitos

- Go 1.27 o superior (el workflow de CI toma la versión definida en `go.mod`)

---

## Ejecución

Abre dos terminales dentro de la raíz del proyecto.

### 1. Iniciar el backend

En Linux o macOS:

```bash
PORT=8081 go run ./backend
```

En Windows PowerShell:

```powershell
$env:PORT="8081"
go run ./backend
```

El backend quedará disponible en `http://localhost:8081`.

### 2. Iniciar el balanceador

En otra terminal:

```bash
go run ./loadbalancer
```

El balanceador escuchará en `http://localhost:8080`.

---

## Prueba

Con ambos servicios en ejecución:

```bash
curl http://localhost:8080
```

Respuesta esperada:

```text
Hola desde el puerto 8081
```

---

## Compilación

```bash
go build ./...
```

---

## Estado actual

- Backend HTTP basado en `net/http` con `ServeMux` y ruta `GET /`
- Puerto del backend configurable mediante la variable de entorno `PORT`
- Proxy reverso basado en `httputil.NewSingleHostReverseProxy`
- Balanceo hacia un único backend fijo en `http://localhost:8081`
- Separación del código en carpetas independientes (`backend/` y `loadbalancer/`)
- `.gitignore` configurado
- Integración continua con GitHub Actions usando la versión de Go definida en `go.mod`

---

## Próximas mejoras

- [ ] Varios backends configurables
- [ ] Health checks para comprobar disponibilidad
- [ ] Verificación concurrente de endpoints HTTP
- [ ] Selección mediante round robin u otros algoritmos
- [ ] Gestión de errores y reintentos
- [ ] Configuración por archivo (YAML/JSON) para backends y timeouts
- [ ] Apagado ordenado (graceful shutdown)
- [ ] Logs estructurados y métricas básicas
- [ ] Pruebas automatizadas
- [ ] Benchmarks con `hey` / `wrk`

---

## Decisiones de diseño

- **`httputil.NewSingleHostReverseProxy`**: forma idiomática de la librería estándar para construir un proxy reverso; maneja cabeceras, streaming y errores sin dependencias externas.
- **`ServeMux` y ruta `GET /`**: enrutamiento explícito y compatible con los métodos HTTP modernos de Go.
- **Concurrencia vía `net/http`**: cada solicitud se atiende en su propia goroutine; el proxy se mantiene sin estado.
- **Puerto configurable en el backend**: permite ejecutarlo en distintos puertos sin recompilar y facilita las pruebas locales.
- **Separación backend / loadbalancer**: permite probar el proxy de forma aislada y añadir más backends en el futuro sin tocar el código del servidor de pruebas.
- **CI basada en `go.mod`**: evita fijar una versión de Go duplicada en el workflow y mantiene consistencia con el proyecto.

---

## Estructura del proyecto

```text
.
├── .github/
│   └── workflows/
├── backend/
│   └── main.go
├── loadbalancer/
│   └── main.go
├── .gitignore
├── go.mod
└── README.md
```

---

## Benchmark (cuando esté disponible)

```bash
hey -n 10000 -c 100 http://localhost:8080/
```