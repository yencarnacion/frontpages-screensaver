package main

import (
	"embed"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
)

//go:embed static/*
var staticFiles embed.FS

// Server holds HTTP handlers and shared state.
type Server struct {
	mux             *http.ServeMux
	frontpages      []Frontpage
	rotationSeconds int
}

// NewServer constructs the HTTP server mux for the screensaver.
func NewServer(frontpages []Frontpage, rotationSeconds int) *Server {
	s := &Server{
		mux:             http.NewServeMux(),
		frontpages:      frontpages,
		rotationSeconds: rotationSeconds,
	}

	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/api/screensaver/frontpages", s.handleFrontpages)
}

// Handler returns the underlying http.Handler for use with ListenAndServe.
func (s *Server) Handler() http.Handler {
	return s.mux
}

// handleIndex serves the main screensaver HTML page.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	f, err := staticFiles.Open("static/index.html")
	if err != nil {
		log.Printf("error opening embedded index.html: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := io.Copy(w, f); err != nil {
		log.Printf("error writing index.html response: %v", err)
	}
}

// handleFrontpages returns the in-memory list of front pages as JSON.
// It also exposes the rotation interval via the X-Rotation-Seconds header
// so the frontend can use the same configuration.
func (s *Server) handleFrontpages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Rotation-Seconds", strconv.Itoa(s.rotationSeconds))

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s.frontpages); err != nil {
		log.Printf("error encoding frontpages response: %v", err)
	}
}


