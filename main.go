package main

import (
	"log"
	"net/http"

	"github.com/f-duke/go-loadbalancer/loadbalancer"
)

func main() {
	// Cargamos la config una sola vez y la reutilizamos para todo
	config, err := loadbalancer.CargarConfiguracion()
	if err != nil {
		log.Fatal(err)
	}

	// Armamos un proxy por cada backend configurado
	balanceador := loadbalancer.PrepararBalanceador(config)

	// Arrancamos los chequeos antes de escuchar. La primera ronda es síncrona,
	// así las primeras peticiones ya ven el estado real de los backends.
	loadbalancer.IniciarChequeos(balanceador)

	// ListenAndServe no vuelve salvo que falle, por eso el Fatal
	log.Fatal(http.ListenAndServe(":"+config.PuertoBalanceador, balanceador))
}
