package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"static-multiserver/internal/config"
	"static-multiserver/internal/server"
)

func main() {
	cfgPath := flag.String("config", "config/projects.json", "Path to projects.json config")
	addr := flag.String("addr", ":8080", "Address to listen on")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(2)
	}

	handler := server.New(cfg)

	log.Printf("starting server on %s", *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
