package loadbalancer

import (
	"net/http"
	"time"
)

func IniciarChequeos(balancer *Balancer) {
	// Creamos un cliente HTTP con un timeout para los chequeos de salud
	client := &http.Client{Timeout: 5 * time.Second}

	go func() {
		for {
			for i := range balancer.Backends {
				chequearBackend(client, balancer, i)
			}
			time.Sleep(5 * time.Second)
		}
	}()
}

func chequearBackend(client *http.Client, balancer *Balancer, index int) {
	resp, err := client.Get(balancer.Backends[index].URL.String())

	alive := err == nil && resp.StatusCode >= 200 && resp.StatusCode < 400

	// Cerramos el cuerpo de la respuesta si no es nulo para evitar fugas de recursos
	if resp != nil {
		resp.Body.Close()
	}

	balancer.mu.Lock()
	balancer.Backends[index].isAlive = alive
	balancer.mu.Unlock()
}
