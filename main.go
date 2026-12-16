package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/f-duke/go-loadbalancer/loadbalancer"
)

const gracefulShutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	config, err := loadbalancer.CargarConfiguracion()
	if err != nil {
		return err
	}

	balanceador, err := loadbalancer.PrepararBalanceador(config)
	if err != nil {
		return err
	}

	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	healthCtx, stopHealthChecks := context.WithCancel(signalCtx)
	defer stopHealthChecks()
	loadbalancer.IniciarChequeos(healthCtx, balanceador)

	server := &http.Server{
		Addr:    ":" + config.PuertoBalanceador,
		Handler: balanceador,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("error del servidor HTTP: %w", err)
		}
		return nil
	case <-signalCtx.Done():
		log.Print("Señal de apagado recibida; cerrando el servidor")
		stopHealthChecks()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), gracefulShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			if closeErr := server.Close(); closeErr != nil {
				return fmt.Errorf("apagado ordenado falló: %v; cierre forzado falló: %w", err, closeErr)
			}
			return fmt.Errorf("apagado ordenado falló: %w", err)
		}

		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("error del servidor HTTP: %w", err)
		}
		return nil
	}
}
