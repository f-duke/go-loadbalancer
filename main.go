package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hola")
	})

	log.Println("Servidor escuchando en : 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
