package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"greenhouse-experiment-coordinator/internal/api"
	"greenhouse-experiment-coordinator/internal/service"
	"greenhouse-experiment-coordinator/internal/store"
)

func main() {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	serviceLayer := service.New(store.New(), service.SystemClock{})
	server := &http.Server{Addr: ":" + port, Handler: api.New(serviceLayer).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("greenhouse experiment coordinator listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
