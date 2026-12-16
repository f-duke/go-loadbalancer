package loadbalancer

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const defaultProxyResponseHeaderTimeout = 10 * time.Second

type Config struct {
	PuertoBalanceador          string
	URLsBackends               []string
	ProxyResponseHeaderTimeout time.Duration
}

func CargarConfiguracion() (Config, error) {
	_ = godotenv.Load()

	port := strings.TrimSpace(os.Getenv("LB_PORT"))
	if port == "" {
		return Config{}, fmt.Errorf("falta la variable LB_PORT")
	}

	backendURLs, err := loadBackendURLs()
	if err != nil {
		return Config{}, err
	}

	proxyTimeout := defaultProxyResponseHeaderTimeout
	if value := strings.TrimSpace(os.Getenv("PROXY_RESPONSE_HEADER_TIMEOUT")); value != "" {
		proxyTimeout, err = time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf("PROXY_RESPONSE_HEADER_TIMEOUT inválido: %w", err)
		}
		if proxyTimeout <= 0 {
			return Config{}, fmt.Errorf("PROXY_RESPONSE_HEADER_TIMEOUT debe ser mayor que cero")
		}
	}

	config := Config{
		PuertoBalanceador:          port,
		URLsBackends:               backendURLs,
		ProxyResponseHeaderTimeout: proxyTimeout,
	}

	return config, nil
}

func loadBackendURLs() ([]string, error) {
	if value := strings.TrimSpace(os.Getenv("BACKEND_URLS")); value != "" {
		parts := strings.Split(value, ",")
		urls := make([]string, 0, len(parts))
		for i, part := range parts {
			backendURL := strings.TrimSpace(part)
			if backendURL == "" {
				return nil, fmt.Errorf("BACKEND_URLS contiene una entrada vacía en la posición %d", i+1)
			}
			urls = append(urls, backendURL)
		}
		return urls, nil
	}

	first := strings.TrimSpace(os.Getenv("BACKEND1_URL"))
	second := strings.TrimSpace(os.Getenv("BACKEND2_URL"))
	if first == "" || second == "" {
		return nil, fmt.Errorf("configura BACKEND_URLS o ambas variables BACKEND1_URL y BACKEND2_URL")
	}

	return []string{first, second}, nil
}
