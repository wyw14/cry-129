package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pulpflow/internal/api"
	"pulpflow/internal/service"
)

func main() {
	address := os.Getenv("PULPFLOW_ADDR")
	if address == "" {
		address = "127.0.0.1:21229"
	}
	dataDirectory := os.Getenv("PULPFLOW_DATA")
	if dataDirectory == "" {
		dataDirectory = "data"
	}
	rootContext, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	runtime, err := service.New(service.Config{DataDirectory: dataDirectory})
	if err != nil {
		log.Fatal(err)
	}
	if err := runtime.Start(rootContext); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              address,
		Handler:           api.New(runtime, nil).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	done := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		done <- err
	}()
	if os.Getenv("PULPFLOW_SELF_PROBE") == "1" {
		go runProbe(rootContext, address)
	}
	select {
	case err := <-done:
		if err != nil {
			log.Print(err)
		}
	case <-rootContext.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Print(err)
		}
	}
	if err := runtime.Stop(); err != nil {
		log.Print(err)
	}
}

func runProbe(ctx context.Context, address string) {
	timer := time.NewTimer(200 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return
	case <-timer.C:
	}
	probeContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	paths := []string{"/healthz", "/api/operations", "/api/equipment", "/api/interlocks", "/api/incidents"}
	results, err := api.Probe(probeContext, nil, "http://"+address, paths)
	if err != nil {
		log.Printf("startup probe failed: %v", err)
		return
	}
	log.Printf("startup probe passed for %d routes", len(results))
}
