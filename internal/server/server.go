package server

import (
	"log"
	"net/http"

	"lerss/internal/handlers"
	"lerss/internal/storage/sqlite"
)

type Server struct {
	mux *http.ServeMux
	db  *sqlite.DB
}

func New(db *sqlite.DB) *Server {
	s := &Server{
		mux: http.NewServeMux(),
		db:  db,
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	// Static files
	fileServer := http.FileServer(http.Dir("./ui/static"))
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	// Application routes
	s.mux.HandleFunc("GET /", handlers.HandleIndex(s.db))
	// Example routes:
	// s.mux.HandleFunc("GET /feed/{id}", handlers.HandleFeed(s.db))
	// s.mux.HandleFunc("POST /discover", handlers.HandleDiscover(s.db))
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Simple middleware could go here (e.g. logging)
	log.Printf("%s %s", r.Method, r.URL.Path)
	s.mux.ServeHTTP(w, r)
}
