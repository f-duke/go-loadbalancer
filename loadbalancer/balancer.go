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

	//Creamos un slice de Backends
	vivos := make([]*Backend, 0, len(b.Backends))
	for i := range b.Backends {
		if b.Backends[i].isAlive {
			vivos = append(vivos, &b.Backends[i])
		}
	}

	if len(vivos) == 0 {
		b.mu.Unlock()
		http.Error(w, "No hay servidores disponibles", http.StatusServiceUnavailable)
		return
	}

	//Vamos a elegir posicion de la lista de vivos y seleccionamos 1
	proxy := vivos[b.Turno%len(vivos)].Proxy

	//Vamos al siguiente
	b.Turno++

	// Liberamos el lock antes de llamar a ServeHTTP, ya hicimos nuestro trabajo
	b.mu.Unlock()
	proxy.ServeHTTP(w, r)
}

func PrepararBalanceador() *Balancer {
	//obtenemos las URLS DE LAS CONFIG
	cfg, err := CargarConfiguracion()
	if err != nil {
		log.Fatalf("Error al cargar la configuración: %v", err)
	}

	b := &Balancer{}

	// Parseamos las URLs y creamos los proxies
	for _, backendURL := range cfg.URLsBackends {
		parsedURL, err := url.Parse(backendURL)
		if err != nil {
			log.Printf("Backend inválido (%s): %v — se omite", backendURL, err)
			continue
		}
		b.Backends = append(b.Backends, Backend{
			URL:   parsedURL,
			Proxy: httputil.NewSingleHostReverseProxy(parsedURL)})
	}
	return b
}
