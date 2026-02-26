package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server описывает HTTP‑сервер приложения.
type Server struct {
	logger     *log.Logger
	HTTPServer *http.Server
}

// New создаёт и настраивает HTTP‑сервер приложения.
func New(logger *log.Logger) *Server {

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.Index)
	mux.HandleFunc("/upload", handlers.Upload)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	s := &Server{
		logger:     logger,
		HTTPServer: srv,
	}
	return s
}
