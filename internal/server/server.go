package server

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/GoFishka/go-sprint6-service/internal/handlers"
)

func StartServer() *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HtmlFormHandler)
	mux.HandleFunc("/upload", handlers.UploadFormHandler)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
		ErrorLog:     log.New(os.Stderr, "server: ", log.LstdFlags|log.Lshortfile),
	}

	return server
}
