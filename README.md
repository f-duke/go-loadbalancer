# go-loadbalancer

Servidor HTTP concurrente escrito en Go.

Este proyecto forma parte de una implementación gradual de un balanceador de cargas. Actualmente ofrece un servidor HTTP básico con un puerto configurable mediante una variable de entorno.

## Requisitos

- Go 1.27 o superior

## Ejecución

Inicia el servidor con el puerto predeterminado (`8080`):

```bash
go run main.go
```

Para utilizar otro puerto:

```bash
PORT=3000 go run main.go
```

Después, abre `http://localhost:8080` o el puerto que hayas configurado.

También puedes compilar y ejecutar el binario:

```bash
go build -o go-loadbalancer .
./go-loadbalancer
```

En Windows, usa:

```powershell
go build -o go-loadbalancer.exe .
.\go-loadbalancer.exe
```

## Funcionalidad actual

- Servidor HTTP basado en `net/http`
- Puerto configurable con la variable de entorno `PORT`
- Puerto `8080` como valor predeterminado
- Respuesta HTTP con el puerto configurado

## Próximas mejoras

- Verificación concurrente de endpoints HTTP
- Comprobación periódica de disponibilidad
- Selección de endpoints mediante algoritmos de balanceo
- Gestión de errores y reintentos
- Pruebas automatizadas
- Integración continua con GitHub Actions
