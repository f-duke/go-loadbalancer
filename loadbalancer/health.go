package loadbalancer

import (
	"net/http"
	"sync"
	"time"
)

func IniciarChequeos(balancer *Balancer) {
	// Timeout para que un backend colgado no deje la ronda trabada
	client := &http.Client{Timeout: 5 * time.Second}

	revisarTodos := func() {
		var wg sync.WaitGroup

		// Un goroutine por backend: la ronda tarda lo que el más lento, no la suma de todos
		for index := range balancer.Backends {
			wg.Add(1)

			go func(i int) {
				defer wg.Done()
				chequearBackend(client, balancer, i)
			}(index)
		}
		wg.Wait()
	}

	// Primera ronda síncrona para no arrancar con todos los backends en false
	revisarTodos()

	// Y después seguimos revisando cada 5 segundos de por vida
	go func() {
		for {
			time.Sleep(5 * time.Second)
			revisarTodos()
		}
	}()
}

func chequearBackend(client *http.Client, balancer *Balancer, index int) {
	// JoinPath evita que quede //health si la URL del backend termina en /
	resp, err := client.Get(balancer.Backends[index].URL.JoinPath("health").String())

	// Si hay error de red o status fuera de 2xx/3xx lo tomamos como caído
	alive := false

	if err == nil {
		alive = resp.StatusCode >= 200 && resp.StatusCode < 400
		resp.Body.Close()
	}

	// El lock solo cubre la escritura del estado
	balancer.mu.Lock()
	balancer.Backends[index].isAlive = alive
	balancer.mu.Unlock()
}
