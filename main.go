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

	//Creamos los backends
	balanceador := loadbalancer.PrepararBalanceador(config)

	loadbalancer.IniciarChequeos(balanceador)

	log.Fatal(http.ListenAndServe(":"+config.PuertoBalanceador, balanceador))

}
