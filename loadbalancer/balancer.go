package loadbalancer

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
)

// Backend es un destino del balanceador con su proxy ya armado.
// isAlive lo leen/escriben los chequeos y ServeHTTP, así que va protegido por Balancer.mu.
type Backend struct {
	URL     *url.URL
	isAlive bool
	Proxy   *httputil.ReverseProxy
}

// Balancer reparte las peticiones en round robin entre los backends vivos.
type Balancer struct {
	Backends []Backend
	Turno    int // siguiente posición a elegir dentro de la lista de vivos
	mu       sync.Mutex
}

func (b *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()

	// Nos quedamos solo con los backends que están vivos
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

	// Turno % len(vivos) da la posición, así reaprovechamos el contador aunque cambie la lista
	proxy := vivos[b.Turno%len(vivos)].Proxy
	b.Turno++

	// Soltamos el lock antes de reenviar: la respuesta del backend puede tardar
	// y no queremos frenar el resto de peticiones mientras tanto
	b.mu.Unlock()
	proxy.ServeHTTP(w, r)
}

// PrepararBalanceador arma un Backend (URL + proxy) por cada URL de la config.
// La config ya viene validada, pero si algo no parsea lo salteamos en vez de tirar el proceso.
func PrepararBalanceador(cfg Config) *Balancer {
	b := &Balancer{}

	for _, backendURL := range cfg.URLsBackends {
		parsedURL, err := url.Parse(backendURL)
		if err != nil {
			log.Printf("Backend inválido (%s): %v — se omite", backendURL, err)
			continue
		}
		// isAlive arranca en false; el primer chequeo de salud lo actualiza
		b.Backends = append(b.Backends, Backend{
			URL:   parsedURL,
			Proxy: httputil.NewSingleHostReverseProxy(parsedURL),
		})
	}
	return b
}
