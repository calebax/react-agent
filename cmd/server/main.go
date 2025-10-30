package main

import (
	"log"
	"os"
	"react-xlsx/internal/server"
)

func main() {
	// Honor GIN_MODE if provided; default to debug
	if os.Getenv("GIN_MODE") == "" {
		_ = os.Setenv("GIN_MODE", "release")
	}

	r := server.NewRouter()
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	log.Printf("Listening on http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
