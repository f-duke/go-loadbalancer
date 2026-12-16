package loadbalancer

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

const (
	healthCheckInterval = 5 * time.Second
	// Un backend que no responde dentro del límite no debe frenar los chequeos.
	healthCheckTimeout = 2 * time.Second
)

func IniciarChequeos(balancer *Balancer) {
	client := &http.Client{Timeout: healthCheckTimeout}
	// Revisamos una vez de inmediato para no esperar al primer intervalo.
	checkBackends(balancer, client)

	go func() {
		ticker := time.NewTicker(healthCheckInterval)
		defer ticker.Stop()

		for range ticker.C {
			checkBackends(balancer, client)
		}
	}()
}

func checkBackends(balancer *Balancer, client *http.Client) {
	for i := range balancer.backends {
		backendURL := balancer.backends[i].url
		resp, err := client.Get(backendURL)
		if err == nil {
			// Solo una respuesta 2xx indica que el backend puede recibir solicitudes.
			if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
				err = fmt.Errorf("respuesta HTTP %s", resp.Status)
			}
			resp.Body.Close()
		}

		healthy := err == nil
		// El balanceador usa el mismo candado al consultar este estado.
		balancer.mu.Lock()
		wasHealthy := balancer.backends[i].healthy
		balancer.backends[i].healthy = healthy
		balancer.mu.Unlock()

		// Evitamos repetir el mismo mensaje mientras el estado no cambie.
		if wasHealthy == healthy {
			continue
		}
		if healthy {
			log.Printf("Backend saludable: %s", backendURL)
		} else {
			log.Printf("Backend no saludable (%s): %v", backendURL, err)
		}
	}
}
