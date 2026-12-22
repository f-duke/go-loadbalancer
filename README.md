# go-loadbalancer

Un balanceador de carga HTTP con round robin escrito en Go. El proxy reparte las peticiones entre los backends que configures y deja de enviar tráfico a los que no respondan en `/health`. Incluye un backend mínimo para poder probarlo sin levantar nada aparte.

[![CI](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml/badge.svg)](https://github.com/f-duke/go-loadbalancer/actions/workflows/go.yml)

*Proyecto de aprendizaje. No está desplegado; el objetivo es practicar concurrencia y `net/http` en Go.*

## Cómo funciona

```text
Cliente
   │  http://localhost:9090
   ▼
Balanceador (round robin)
   ├──▶ Backend 1  http://localhost:8080
   └──▶ Backend 2  http://localhost:8090
```

Con dos backends, las peticiones van una a cada uno por turnos: la primera al backend 1, la segunda al 2, la tercera al 1 y así. Cada 5 segundos el balanceador consulta `/health` en cada backend y descarta temporalmente los que fallen. Si no queda ninguno vivo, responde `503`.

## Cómo correrlo

Necesitas Go 1.27.4 o superior. Crea un `.env` en la raíz del proyecto:

```dotenv
PORT=8080
LB_PORT=9090
BACKEND_URLS=http://localhost:8080,http://localhost:8090
```

Después abre tres terminales en la raíz y ejecuta:

```bash
# terminal 1: primer backend
go run ./backend

# terminal 2: segundo backend (pisa el PORT del .env)
PORT=8090 go run ./backend

# terminal 3: balanceador
go run .
```

En PowerShell, para el segundo backend:

```powershell
$env:PORT="8090"
go run ./backend
```

La variable de la terminal gana sobre la del `.env` porque `godotenv` no sobrescribe variables que ya existen en el entorno.

## Configuración

| Variable | Dónde se usa | Qué hace | Valor por defecto |
|---|---|---|---|
| `PORT` | Backend | Puerto en el que escucha el backend | `8080` |
| `LB_PORT` | Balanceador | Puerto del proxy | Obligatoria |
| `BACKEND_URLS` | Balanceador | URLs de los backends separadas por comas | Obligatoria |

El balanceador no arranca si falta `LB_PORT` o `BACKEND_URLS`, o si alguna URL no es `http` o `https`.

## Cómo probarlo

Con los tres procesos arriba, pide varias veces la raíz del balanceador:

```bash
for i in 1 2 3 4; do curl -s http://localhost:9090; done
```

La salida alterna entre los dos puertos:

```text
Hola desde el puerto 8080
Hola desde el puerto 8090
Hola desde el puerto 8080
Hola desde el puerto 8090
```

Si matas uno de los backends y esperas unos segundos, las peticiones pasan a ir todas al que sigue vivo. Con los dos caídos obtienes `503 Service Unavailable`.

Las pruebas automatizadas se ejecutan con:

```bash
go test ./...
```

Cubren el reparto round robin, el salto de backends caídos, el `503`, los chequeos de salud, la validación de la configuración y el soporte de más de dos backends. El workflow de GitHub Actions (`.github/workflows/go.yml`) corre `go build -v ./...` y `go test -v ./...` en cada push y pull request a `main`.

## Notas de implementación

- **Un proxy por backend.** `PrepararBalanceador` crea un `httputil.ReverseProxy` para cada URL al arrancar. El mutex solo protege la elección del turno y la lista de vivos; se libera antes de reenviar la petición para no serializar el tráfico.
- **Chequeos fail-closed.** Los backends empiezan como caídos y `IniciarChequeos` hace una primera ronda síncrona antes de aceptar tráfico, así que las primeras peticiones ya ven el estado real. Cada chequeo tiene un timeout de 5 segundos y considera vivo cualquier 2xx o 3xx.
- **Configuración estricta.** `CargarConfiguracion` valida cada URL con `url.ParseRequestURI` (esquema `http`/`https` y host presente), ignora entradas vacías al separar por comas y falla si falta alguna variable obligatoria.
- **Backend mínimo.** Usa `http.ServeMux` con `/` y `/health`, y `godotenv` para leer el `.env`. El `PORT` definido en la terminal tiene prioridad sobre el archivo.
