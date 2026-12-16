package loadbalancer

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
)

type Balancer struct {
	proxies []*httputil.ReverseProxy
	turno   int
	mu      sync.Mutex
}

// ServeHTTP implements [http.Handler].
func (b *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()

	if len(b.proxies) == 0 {
		http.Error(w, "No hay servidores disponibles", http.StatusServiceUnavailable)
		b.mu.Unlock()

		return
	}

	proxy := b.proxies[b.turno]
	b.turno = (b.turno + 1) % len(b.proxies)
	b.mu.Unlock()

	proxy.ServeHTTP(w, r)
}

func PrepararBalanceador() *Balancer {
	//obtenemos las URLS DE LAS CONFIG
	cfg, err := CargarConfiguracion()
	if err != nil {
		log.Fatalf("Error al cargar la configuración: %v", err)
	}

	proxies := make([]*httputil.ReverseProxy, 0, len(cfg.URLsBackends))

	// Parseamos las URLs y creamos los proxies
	for i, backendURL := range cfg.URLsBackends {
		parsedURL, err := url.Parse(backendURL)
		if err != nil {
			log.Printf("Backend %d inválido (%s): %v — se omite", i, backendURL, err)
			continue
		}
		proxies = append(proxies, httputil.NewSingleHostReverseProxy(parsedURL))
	}
	return &Balancer{proxies: proxies}
}
