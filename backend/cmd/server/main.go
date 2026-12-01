package main

import (
	"log"
	"net/http"

	"launchpad-backend/internal/config"
	lhttp "launchpad-backend/internal/http"
)

func main() {
	cfg := config.Load()
	mux := http.NewServeMux()
	lhttp.Routes(mux)
	addr := ":" + cfg.Port
	log.Printf("launchpad-backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
