package loadbalancer

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
)

type Backend struct {
	URL     *url.URL
	isAlive bool
	Proxy   *httputil.ReverseProxy
}
type Balancer struct {
	Backends []Backend
	Turno    int
	mu       sync.Mutex
}

// ServeHTTP implements [http.Handler].
func (b *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()

	aliveIndexes := make([]int, 0, len(b.Backends))
	for i := range b.Backends {
		if b.Backends[i].isAlive {
			aliveIndexes = append(aliveIndexes, i)
		}
	}

	if len(aliveIndexes) == 0 {
		b.mu.Unlock()
		http.Error(w, "No hay servidores disponibles", http.StatusServiceUnavailable)
		return
	}

	//Vamos a elegir posicion de la lista de vivos y seleccionamos 1
	selected := aliveIndexes[b.Turno%len(aliveIndexes)]

	//Ya que seleccione uno, pasale el turno al sgt vivo
	b.Turno = (b.Turno + 1) % len(aliveIndexes)

	// Obtenemos el proxy del backend seleccionado
	proxy := b.Backends[selected].Proxy

	// Liberamos el lock antes de llamar a ServeHTTP para evitar deadlocks
	b.mu.Unlock()
	proxy.ServeHTTP(w, r)
}

func PrepararBalanceador() *Balancer {
	//obtenemos las URLS DE LAS CONFIG
	cfg, err := CargarConfiguracion()
	if err != nil {
		log.Fatalf("Error al cargar la configuración: %v", err)
	}

	backends := make([]Backend, 0, len(cfg.URLsBackends))

	// Parseamos las URLs y creamos los proxies
	for i, backendURL := range cfg.URLsBackends {
		parsedURL, err := url.Parse(backendURL)
		if err != nil {
			log.Printf("Backend %d inválido (%s): %v — se omite", i, backendURL, err)
			continue
		}
		backends = append(backends, Backend{
			URL:     parsedURL,
			isAlive: false,
			Proxy:   httputil.NewSingleHostReverseProxy(parsedURL),
		})
	}

	return &Balancer{Backends: backends}
}
