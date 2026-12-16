package loadbalancer

import (
	"log"
	"net/http"
	"time"
)

func IniciarChequeos(balancer *Balancer) {
	alive := []bool{true, true}

	cfg, err := CargarConfiguracion()
	if err != nil {
		log.Fatalf("Error al cargar la configuración: %v", err)
	}

	go func() {
		for {
			for i, u := range cfg.URLsBackends {
				resp, err := http.Get(u)
				if err != nil {
					balancer.mu.Lock()
					alive[i] = false
					balancer.mu.Unlock()
				} else {
					balancer.mu.Lock()
					alive[i] = true
					balancer.mu.Unlock()
					resp.Body.Close()
				}
			}
			time.Sleep(5 * time.Second)
		}
	}()
}
