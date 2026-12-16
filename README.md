# go-loadbalancer

Balanceador de carga HTTP con round robin escrito en Go. El servidor recibe solicitudes y las distribuye entre los backends saludables configurados por variables de entorno.

[![CI](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml/badge.svg)](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml)

Este proyecto contiene un backend HTTP sencillo y un proxy reverso que distribuye las solicitudes entre una o más instancias backend mediante round robin.

## Arquitectura

```text
Cliente
   |
   | http://localhost:9090
   v
Balanceador
   |
   +---------- round robin ----------+
   |                                 |
   v                                 v
Backend 1                         Backend 2
http://localhost:8080             http://localhost:8090
```

Cuando ambos backends del ejemplo están saludables, el balanceador alterna las solicitudes:

```text
Solicitud 1 -> Backend 1
Solicitud 2 -> Backend 2
Solicitud 3 -> Backend 1
Solicitud 4 -> Backend 2
```

## Componentes

### Backend

Ubicado en `backend/main.go`.

- Utiliza `net/http` y `http.NewServeMux`.
- Responde en la ruta `/`.
- Carga variables desde `.env` con `godotenv`.
- Usa `PORT` para configurar su puerto.
- Usa `8080` si `PORT` no está definida.
- Devuelve el puerto en el que está ejecutándose.

### Balanceador

El ejecutable está en `main.go`; la lógica del balanceador está en el paquete `loadbalancer/`.

- Utiliza `httputil.NewSingleHostReverseProxy`.
- Carga la configuración desde variables de entorno o `.env` con `godotenv`.
- Lee `LB_PORT`, `BACKEND_URLS` y `PROXY_RESPONSE_HEADER_TIMEOUT`.
- Acepta cualquier cantidad de backends en `BACKEND_URLS`, separados por comas. También admite `BACKEND1_URL` y `BACKEND2_URL` como respaldo para configuraciones anteriores.
- Valida que las variables requeridas estén configuradas y que las URL de los backends sean absolutas con esquema `http` o `https`.
- Crea un proxy inverso para cada backend.
- Reparte las solicitudes con round robin.
- Comprueba cada backend antes de empezar a escuchar y luego cada 5 segundos.
- Usa un timeout de 2 segundos para cada chequeo; solo considera saludables las respuestas HTTP 2xx.
- Como el chequeo inicial es secuencial, el inicio puede retrasarse hasta 2 segundos por cada backend que agote el timeout.
- Limita a 10 segundos por defecto la espera de las cabeceras de respuesta del backend. Este valor se puede configurar.
- Omite los backends no saludables y devuelve `503 Service Unavailable` si ninguno está disponible.
- Usa `sync.Mutex` para proteger el estado de salud y el turno entre solicitudes concurrentes.
- Al recibir Ctrl+C o SIGTERM, cancela los chequeos y espera hasta 10 segundos para cerrar las solicitudes activas.

## Requisitos

- Go 1.27.4 o superior
- Una o más instancias backend disponibles
- Variables de entorno configuradas o un archivo `.env` en la raíz del proyecto

## Configuración

Crea un archivo `.env` en la raíz del proyecto:

```dotenv
PORT=8080
LB_PORT=9090
BACKEND_URLS=http://localhost:8080,http://localhost:8090
PROXY_RESPONSE_HEADER_TIMEOUT=10s
```

Variables:

| Variable | Componente | Descripción | Valor predeterminado |
|---|---|---|---|
| `PORT` | Backend | Puerto del servidor backend | `8080` |
| `LB_PORT` | Balanceador | Puerto del proxy inverso | Sin valor predeterminado |
| `BACKEND_URLS` | Balanceador | URL absolutas `http` o `https`, separadas por comas | Sin valor predeterminado |
| `BACKEND1_URL`, `BACKEND2_URL` | Balanceador | Configuración anterior; se usa si `BACKEND_URLS` no está definida | Sin valor predeterminado |
| `PROXY_RESPONSE_HEADER_TIMEOUT` | Balanceador | Tiempo máximo para recibir las cabeceras del backend (formato Go, por ejemplo `10s`) | `10s` |

Si `BACKEND_URLS` tiene un valor, tiene prioridad sobre las variables antiguas. Si está vacía o no está configurada, deben configurarse `BACKEND1_URL` y `BACKEND2_URL`.

El balanceador no inicia si falta `LB_PORT` o la configuración de backends, si alguna URL no es válida o si el timeout configurado no es positivo.

## Ejecución

Abre tres terminales en la raíz del proyecto.

### 1. Iniciar el primer backend

En Linux o macOS:

```bash
PORT=8080 go run ./backend
```

En Windows PowerShell:

```powershell
$env:PORT="8080"
go run ./backend
```

### 2. Iniciar el segundo backend

Como el backend usa el mismo archivo `.env`, ajusta temporalmente `PORT` al iniciar el proceso.

En Linux o macOS:

```bash
PORT=8090 go run ./backend
```

En Windows PowerShell:

```powershell
$env:PORT="8090"
go run ./backend
```

### 3. Iniciar el balanceador

En otra terminal, desde la raíz del proyecto:

```bash
go run .
```

El balanceador escuchará en `http://localhost:9090` con la configuración mostrada.

## Prueba

Realiza varias solicitudes al balanceador:

```bash
curl http://localhost:9090
curl http://localhost:9090
curl http://localhost:9090
curl http://localhost:9090
```

Las respuestas alternarán entre los dos puertos:

```text
Hola desde el puerto 8080
Hola desde el puerto 8090
Hola desde el puerto 8080
Hola desde el puerto 8090
```

## Compilación y pruebas

Compila todos los paquetes:

```bash
go build ./...
```

Ejecuta las pruebas disponibles:

```bash
go test ./...
```

Las pruebas cubren el round robin, la selección de backends saludables, la respuesta 503, la recuperación, las solicitudes concurrentes, la configuración de varios backends y el timeout de cabeceras.

## Integración continua

El workflow `.github/workflows/go.yml` se ejecuta ante:

- Push a `main`
- Pull requests hacia `main`

El workflow utiliza la versión de Go indicada en `go.mod` y ejecuta:

```bash
go build -v ./...
go test -v ./...
```

## Dependencia

El proyecto usa [`github.com/joho/godotenv`](https://github.com/joho/godotenv) para cargar las variables de entorno desde `.env`.

El módulo se declara en `go.mod` y sus comprobaciones están registradas en `go.sum`.

## Estado actual

- Backend HTTP configurable por entorno
- Ruta `/` implementada con `http.ServeMux`
- Proxies inversos configurados con variables de entorno
- Cantidad configurable de backends mediante `BACKEND_URLS`
- Distribución round robin
- Chequeos de salud con timeout y recuperación automática
- Timeout configurable para las cabeceras de respuesta del backend
- Protección concurrente del turno con `sync.Mutex`
- Apagado ordenado con un límite de 10 segundos
- Validación de variables obligatorias
- Carga de `.env`
- Compilación y pruebas con GitHub Actions

## Limitaciones y próximas mejoras

- El timeout limita la espera de cabeceras; no limita la duración total de una respuesta en streaming.

- [ ] Reintentos ante errores
- [ ] Soporte dinámico para añadir o quitar nodos
- [ ] Métricas y estado del balanceador
- [ ] Logs estructurados
- [ ] Benchmarks con `hey` o `wrk`

## Estructura del proyecto

```text
.
├── .github/
│   └── workflows/
│       └── go.yml
├── main.go
├── backend/
│   └── main.go
├── loadbalancer/
│   ├── balancer.go
│   ├── balancer_test.go
│   ├── config.go
│   ├── config_test.go
│   └── health.go
├── .env (local, ignorado por Git)
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```
