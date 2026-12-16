package loadbalancer

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
)

// Cada backend guarda su dirección, su estado y el proxy que recibe las solicitudes.
type backend struct {
	url     string
	healthy bool
	proxy   *httputil.ReverseProxy
}

type Balancer struct {
	backends []backend
	turno    int
	mu       sync.Mutex
}

// ServeHTTP elige un backend saludable y le reenvía la solicitud.
func (b *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()

	var proxy *httputil.ReverseProxy
	// Buscamos desde el último turno y saltamos los backends que no están saludables.
	for offset := 0; offset < len(b.backends); offset++ {
		index := (b.turno + offset) % len(b.backends)
		if b.backends[index].healthy {
			proxy = b.backends[index].proxy
			// La próxima solicitud empieza después del backend elegido.
			b.turno = (index + 1) % len(b.backends)
			break
		}
	}
	b.mu.Unlock()

	if proxy == nil {
		http.Error(w, "No hay servidores disponibles", http.StatusServiceUnavailable)
		return
	}

	// Liberamos el candado antes de reenviar; una respuesta lenta no bloquea otras solicitudes.
	proxy.ServeHTTP(w, r)
}

func PrepararBalanceador(cfg Config) (*Balancer, error) {
	if len(cfg.URLsBackends) == 0 {
		return nil, fmt.Errorf("se requiere al menos un backend")
	}
	if cfg.ProxyResponseHeaderTimeout <= 0 {
		return nil, fmt.Errorf("el timeout de respuesta del proxy debe ser mayor que cero")
	}

	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("http.DefaultTransport no es un *http.Transport")
	}
	transport := defaultTransport.Clone()
	transport.ResponseHeaderTimeout = cfg.ProxyResponseHeaderTimeout

	backends := make([]backend, 0, len(cfg.URLsBackends))
	for i, backendURL := range cfg.URLsBackends {
		target, err := url.Parse(backendURL)
		if err != nil {
			return nil, fmt.Errorf("URL del backend %d inválida: %w", i+1, err)
		}

		if target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
			return nil, fmt.Errorf("URL del backend %d debe ser absoluta y usar http o https", i+1)
		}

		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.Transport = transport
		backends = append(backends, backend{
			url:     target.String(),
			healthy: true,
			proxy:   proxy,
		})
	}

	return &Balancer{backends: backends}, nil
}
