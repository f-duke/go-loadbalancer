# go-loadbalancer

Balanceador de carga HTTP con round robin escrito en Go. El servidor recibe solicitudes y las reenvía alternativamente a dos backends configurados por variables de entorno.

[![CI](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml/badge.svg)](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml)

Este proyecto contiene un backend HTTP sencillo y un proxy reverso que distribuye las solicitudes entre dos instancias backend mediante round robin.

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

El balanceador alterna las solicitudes entre los dos backends:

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

### Load balancer

El ejecutable está en `main.go`; la lógica del balanceador está en el paquete `loadbalancer/`.

- Utiliza `httputil.NewSingleHostReverseProxy`.
- Carga la configuración desde variables de entorno o `.env` con `godotenv`.
- Lee `LB_PORT`, `BACKEND1_URL` y `BACKEND2_URL`.
- Valida que las tres variables estén configuradas.
- Crea un proxy inverso para cada backend.
- Reparte las solicitudes con round robin.
- Usa `sync.Mutex` para proteger el turno compartido entre solicitudes concurrentes.
- Comprueba periódicamente el estado de los backends.
- Excluye del reparto los backends marcados como caídos.
- Usa un timeout de 5 segundos para cada chequeo HTTP.
- Devuelve `503 Service Unavailable` si no hay proxies disponibles.

## Requisitos

- Go 1.27.4 o superior
- Dos instancias backend disponibles
- Variables de entorno configuradas o un archivo `.env` en la raíz del proyecto

## Configuración

Crea un archivo `.env` en la raíz del proyecto:

```dotenv
PORT=8080
LB_PORT=9090
BACKEND1_URL=http://localhost:8080
BACKEND2_URL=http://localhost:8090
```

Variables:

| Variable | Componente | Descripción | Valor predeterminado |
|---|---|---|---|
| `PORT` | Backend | Puerto del servidor backend | `8080` |
| `LB_PORT` | Balanceador | Puerto del proxy inverso | Sin valor predeterminado |
| `BACKEND1_URL` | Balanceador | URL del primer backend | Sin valor predeterminado |
| `BACKEND2_URL` | Balanceador | URL del segundo backend | Sin valor predeterminado |

El balanceador no inicia si falta `LB_PORT`, `BACKEND1_URL` o `BACKEND2_URL`.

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

Las pruebas automatizadas cubren el reparto round robin, el salto de backends caídos,
la respuesta `503` y la actualización del estado vivo/muerto mediante los chequeos de salud.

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
- Dos proxies inversos configurados con variables de entorno
- Distribución round robin
- Protección concurrente del turno con `sync.Mutex`
- Validación de variables obligatorias
- Validación de URLs HTTP y HTTPS
- Chequeos periódicos de salud
- Pruebas automatizadas del balanceador y los chequeos
- Carga de `.env`
- Compilación y pruebas con GitHub Actions

## Limitaciones y próximas mejoras

- La configuración admite exactamente dos backends.

- [ ] Reintentos ante errores
- [ ] Configuración de más de dos backends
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
