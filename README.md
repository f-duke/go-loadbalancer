# go-loadbalancer

Balanceador de carga HTTP con round robin escrito en Go. El servidor recibe solicitudes y las reenvía alternativamente a uno o más backends configurados por variables de entorno.

[![CI](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml/badge.svg)](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml)

Este proyecto contiene un backend HTTP sencillo y un proxy reverso que distribuye las solicitudes entre las instancias backend configuradas mediante round robin.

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

En el ejemplo con dos backends, el balanceador alterna las solicitudes así:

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
- Responde `GET /health` con el estado del backend (lo usa el balanceador en sus chequeos).
- Carga variables desde `.env` con `godotenv`.
- Usa `PORT` para configurar su puerto.
- Usa `8080` si `PORT` no está definida.
- Devuelve el puerto en el que está ejecutándose.

### Load balancer

El ejecutable está en `main.go`; la lógica del balanceador está en el paquete `loadbalancer/`.

- Utiliza `httputil.NewSingleHostReverseProxy`.
- Carga la configuración desde variables de entorno o `.env` con `godotenv`.
- Lee `LB_PORT` y `BACKEND_URLS` (lista de URLs separadas por comas).
- Valida que ambas variables estén configuradas y que cada URL sea HTTP o HTTPS.
- Crea un proxy inverso para cada backend.
- Reparte las solicitudes con round robin.
- Usa `sync.Mutex` para proteger el turno compartido entre solicitudes concurrentes.
- Comprueba periódicamente el estado de los backends.
- Hace una ronda inicial de chequeos y luego repite cada 5 segundos contra `/health`.
- Considera vivo un backend si responde 2xx/3xx; cualquier error o otro status lo marca caído.
- Excluye del reparto los backends marcados como caídos.
- Usa un timeout de 5 segundos para cada chequeo HTTP.
- Devuelve `503 Service Unavailable` si no hay backends vivos.

## Requisitos

- Go 1.27.4 o superior
- Al menos una instancia backend disponible
- Variables de entorno configuradas o un archivo `.env` en la raíz del proyecto

## Configuración

Crea un archivo `.env` en la raíz del proyecto:

```dotenv
PORT=8080
LB_PORT=9090
BACKEND_URLS=http://localhost:8080,http://localhost:8090
```

Variables:

| Variable | Componente | Descripción | Valor predeterminado |
|---|---|---|---|
| `PORT` | Backend | Puerto del servidor backend | `8080` |
| `LB_PORT` | Balanceador | Puerto del proxy inverso | Sin valor predeterminado |
| `BACKEND_URLS` | Balanceador | URLs de los backends separadas por comas | Sin valor predeterminado |

El balanceador no inicia si falta `LB_PORT` o `BACKEND_URLS`, o si alguna URL de `BACKEND_URLS` es inválida.

## Ejecución

Para el ejemplo con dos backends, abre tres terminales en la raíz del proyecto.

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

Como el backend usa el mismo archivo `.env`, ajusta temporalmente `PORT` al iniciar el proceso. La variable definida en la terminal tiene prioridad sobre la del `.env` porque `godotenv` no sobrescribe variables ya presentes en el entorno.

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

Las respuestas alternarán entre los dos puertos del ejemplo:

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

Las pruebas automatizadas cubren el reparto round robin, el salto de backends caídos,
la respuesta `503`, la actualización del estado vivo/muerto mediante los chequeos de salud,
la validación de configuración y el soporte de múltiples backends.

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
- Rutas `/` y `/health` implementadas con `http.ServeMux`
- Proxies inversos para N backends configurados con variables de entorno
- Distribución round robin
- Protección concurrente del turno con `sync.Mutex`
- Validación de variables obligatorias
- Validación de URLs HTTP y HTTPS
- Chequeos periódicos de salud
- Pruebas automatizadas del balanceador y los chequeos
- Carga de `.env`
- Compilación y pruebas con GitHub Actions

## Limitaciones y próximas mejoras

- [ ] Reintentos ante errores
- [x] Configuración de más de dos backends
- [ ] Soporte dinámico para añadir o quitar nodos
- [ ] Métricas y estado del balanceador
- [ ] Logs estructurados
- [ ] Apagado ordenado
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
│   ├── config.go
│   ├── health.go
│   └── balancer_test.go
├── .env (local, ignorado por Git)
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```
