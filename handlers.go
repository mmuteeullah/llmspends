package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"llmspends/providers"
)

type Server struct {
	mu       sync.RWMutex
	data     *DashboardData
	scanDirs []string
	registry *providers.Registry
}

func NewServer(scanDirs []string, registry *providers.Registry) *Server {
	return &Server{scanDirs: scanDirs, registry: registry}
}

func (s *Server) LoadData() error {
	data, err := parseAllFiles(s.scanDirs, s.registry)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.data = data
	s.mu.Unlock()
	return nil
}

func (s *Server) HandleData(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	data := s.data
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if data == nil {
		w.Write([]byte(`{"error":"no data loaded"}`))
		return
	}
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON: %v", err)
	}
}

func (s *Server) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	if err := s.LoadData(); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	s.HandleData(w, r)
}
