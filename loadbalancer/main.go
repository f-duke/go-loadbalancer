package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

func main() {

	_ = godotenv.Load()

	//Puerto del balanceador de carga
	lbPort := os.Getenv("LB_PORT")

	//URLs de los backends
	urls := []string{
		os.Getenv("BACKEND1_URL"),
		os.Getenv("BACKEND2_URL"),
	}

	var (
		mu           sync.Mutex
		turnoBackend = 1
	)

	//hay que validar que no falte nada
	if urls[0] == "" || urls[1] == "" || lbPort == "" {
		log.Fatal("Faltan variables de entorno. Asegúrate de tener LB_PORT, BACKEND1_URL y BACKEND2_URL configuradas.")
	}

	// Creamos proxies inversos para cada backend
	var proxies []*httputil.ReverseProxy

	// Parseamos las URLs y creamos los proxies
	for _, backendURL := range urls {
		parsedURL, err := url.Parse(backendURL)
		if err != nil {
			log.Fatalf("Error al parsear la URL del backend: %v", err)
		}
		proxies = append(proxies, httputil.NewSingleHostReverseProxy(parsedURL))
	}

	// Manejar las peticiones entrantes y redirigirlas al backend según el turno
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var destino string
		var proxy *httputil.ReverseProxy

		mu.Lock()
		if turnoBackend == 1 {
			proxy = proxies[0]
			turnoBackend = 2
			destino = urls[0]
		} else {
			proxy = proxies[1]
			turnoBackend = 1
			destino = urls[1]
		}

		mu.Unlock()
		log.Print("Enviando datos al servidor..: ", destino)
		proxy.ServeHTTP(w, r)

	})

	log.Println("Servidor escuchando en:", lbPort)
	log.Fatal(http.ListenAndServe(":"+lbPort, nil))
}
