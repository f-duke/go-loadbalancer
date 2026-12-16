package main

import (
	"log"
	"net/http"

	"github.com/f-duke/go-loadbalancer/loadbalancer"
)

func main() {
	config, error := loadbalancer.CargarConfiguracion()
	if error != nil {
		log.Fatal(error)
	}

	balanceador := loadbalancer.PrepararBalanceador()
	loadbalancer.IniciarChequeos(balanceador)

	log.Fatal(http.ListenAndServe(":"+config.PuertoBalanceador, balanceador))

}
