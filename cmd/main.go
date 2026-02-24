package main

import (
	"log"

	"github.com/GoFishka/go-sprint6-service/internal/server"
)

func main() {
	server := server.StartServer()
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
