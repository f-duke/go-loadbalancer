package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	destino, err := url.Parse("http://localhost:8081")
	if err != nil {
		log.Fatal(err)
	}

	proxy := httputil.NewSingleHostReverseProxy(destino)
	log.Println("Servidor escuchando en: 8080")
	log.Fatal(http.ListenAndServe(":8080", proxy))
}
