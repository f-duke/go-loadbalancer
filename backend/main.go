package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {

	mux := http.NewServeMux()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hola desde el puerto %s\n", port)
	})

	log.Println("Servidor escuchando en:", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
