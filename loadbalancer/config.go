package loadbalancer

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config es lo mínimo que necesita el balanceador para arrancar.
type Config struct {
	PuertoBalanceador string
	URLsBackends      []string
}

func CargarConfiguracion() (Config, error) {
	// Intentamos leer .env; si no existe, seguimos con las variables del entorno
	_ = godotenv.Load()

	config := Config{
		PuertoBalanceador: os.Getenv("LB_PORT"),
		URLsBackends:      cargarURLsBackends(),
	}
	if config.PuertoBalanceador == "" || len(config.URLsBackends) == 0 {
		return Config{}, fmt.Errorf("Faltan variables de entorno. Asegúrate de tener LB_PORT y BACKEND_URLS configuradas.")
	}

	// Validamos cada URL antes de crear proxies: solo http/https y con host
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

// cargarURLsBackends agarra BACKEND_URLS y lo separa por comas.
// Ignoramos espacios y entradas vacías para bancar cosas como "url1, url2," sin romper.
func cargarURLsBackends() []string {
	raw := os.Getenv("BACKEND_URLS")
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	partes := strings.Split(raw, ",")
	urls := make([]string, 0, len(partes))
	for _, parte := range partes {
		parte = strings.TrimSpace(parte)
		if parte == "" {
			continue
		}
		urls = append(urls, parte)
	}
	return urls
}
