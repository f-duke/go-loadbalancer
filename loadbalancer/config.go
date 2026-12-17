package loadbalancer

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	PuertoBalanceador string
	URLsBackends      []string
}

func CargarConfiguracion() (Config, error) {
	_ = godotenv.Load()

	config := Config{
		PuertoBalanceador: os.Getenv("LB_PORT"),
		URLsBackends: []string{
			os.Getenv("BACKEND1_URL"),
			os.Getenv("BACKEND2_URL"),
		},
	}
	if config.PuertoBalanceador == "" ||
		config.URLsBackends[0] == "" ||
		config.URLsBackends[1] == "" {
		return Config{}, fmt.Errorf("Faltan variables de entorno. Asegúrate de tener LB_PORT, BACKEND1_URL y BACKEND2_URL configuradas.")
	}

	// Validación de URLs
	for _, rawURL := range config.URLsBackends {
		parsedURL, err := url.ParseRequestURI(rawURL)
		if err != nil {
			return Config{}, fmt.Errorf("URL inválida en la configuración: %s", rawURL)
		}

		scheme := strings.ToLower(parsedURL.Scheme)
		if (scheme != "http" && scheme != "https") || parsedURL.Host == "" {
			return Config{}, fmt.Errorf("URL inválida en la configuración: %s", rawURL)
		}
	}

	return config, nil
}
