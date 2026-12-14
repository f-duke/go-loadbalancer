# go-loadbalancer

Servidor HTTP escrito en Go compuesto por un backend sencillo y un proxy reverso.

El proyecto forma parte de una implementación gradual de un balanceador de cargas. Por ahora, el balanceador envía las solicitudes a un único backend y el backend responde indicando el puerto en el que está ejecutándose.

## Requisitos

- Go 1.27 o superior

## Arquitectura

```text
Cliente
  |
  | http://localhost:8080
  v
Load balancer
  |
  | http://localhost:8081
  v
Backend
```

- `backend/main.go`: servidor HTTP que escucha en el puerto definido por `PORT` o en `8080` por defecto.
- `loadbalancer/main.go`: proxy reverso que escucha en el puerto `8080` y reenvía las solicitudes a `http://localhost:8081`.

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

## Prueba

Con ambos servicios en ejecución, realiza una solicitud:

```bash
curl http://localhost:8080
```

La respuesta será:

```text
Hola desde el puerto 8081
```

## Compilación

Compila ambos programas:

```bash
go build ./...
```

## Estado actual

- Backend HTTP basado en `net/http`
- Puerto del backend configurable mediante la variable de entorno `PORT`
- Proxy reverso basado en `httputil.NewSingleHostReverseProxy`
- Balanceo hacia un único backend fijo en `http://localhost:8081`
- Separación del código en carpetas independientes

## Próximas mejoras

- Varios backends configurables
- Health checks para comprobar disponibilidad
- Verificación concurrente de endpoints HTTP
- Selección mediante round robin u otros algoritmos
- Gestión de errores y reintentos
- Pruebas automatizadas
- Integración continua con GitHub Actions
