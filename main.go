package main

import (
	"log"
	"net/http"

	"github.com/f-duke/go-loadbalancer/loadbalancer"
)

func main() {
	config, err := loadbalancer.CargarConfiguracion()
	if err != nil {
		log.Fatal(err)
	}

	balanceador, err := loadbalancer.PrepararBalanceador(config)
	if err != nil {
		log.Fatal(err)
	}
	loadbalancer.IniciarChequeos(balanceador)

	log.Fatal(http.ListenAndServe(":"+config.PuertoBalanceador, balanceador))
}
