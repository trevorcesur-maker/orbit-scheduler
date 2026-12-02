package main

import (
	"log"
	"net/http"
	"os"

	"github.com/orbitscheduler/orbit/internal/server"
)

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":0"
	}
	log.Printf("Cron scheduler for Orbit jobs listening on %s", addr)
	if err := http.ListenAndServe(addr, server.New()); err != nil {
		log.Fatal(err)
	}
}
