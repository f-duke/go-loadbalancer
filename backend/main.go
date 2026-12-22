package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Si no hay .env seguimos con las variables que ya tenga el entorno
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hola desde el puerto %s\n", port)
	})

	// El balanceador pega acá para saber si el backend sigue vivo
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "ok desde el puerto %s\n", port)
	})

	log.Println("Servidor escuchando en:", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
