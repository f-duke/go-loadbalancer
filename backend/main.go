package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // Cargar variables de entorno desde el archivo .env

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Crear un nuevo enrutador HTTP
	mux := http.NewServeMux()
	// Definir un manejador para la ruta raíz
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hola desde el puerto %s\n", port)
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "ok desde el puerto %s\n", port)
	})

	log.Println("Servidor escuchando en:", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
