package loadbalancer

import (
	"net/http"
	"sync"
	"time"
)

func IniciarChequeos(balancer *Balancer) {
	// Creamos un cliente HTTP con un timeout para los chequeos de salud
	client := &http.Client{Timeout: 5 * time.Second}

	revisarTodos := func() {
		var wg sync.WaitGroup

		//recorremos los backends
		for index := range balancer.Backends {
			wg.Add(1)

			go func(i int) {
				defer wg.Done()
				chequearBackend(client, balancer, i)
			}(index)
		}
		wg.Wait()
	}

	revisarTodos()

	//una corrutina aparte con bucle infinito para verificar disponibilidad
	go func() {
		for {
			time.Sleep(5 * time.Second)
			revisarTodos()
		}
	}()
}

func chequearBackend(client *http.Client, balancer *Balancer, index int) {
	resp, err := client.Get(balancer.Backends[index].URL.JoinPath("health").String())

	alive := false

	if err == nil {
		alive = resp.StatusCode >= 200 && resp.StatusCode < 400
		resp.Body.Close()
	}

	balancer.mu.Lock()
	balancer.Backends[index].isAlive = alive
	balancer.mu.Unlock()
}
