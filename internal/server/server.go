package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/d0kus/assignment2/internal/model"
	"github.com/d0kus/assignment2/internal/store"
)

type Server struct {
	store     *store.Store[string, string]
	requests  atomic.Int64
	startTime time.Time
	mux       *http.ServeMux
}

func NewServer(store *store.Store[string, string]) *Server {
	s := &Server{
		store:     store,
		startTime: time.Now(),
		mux:       http.NewServeMux(),
	}

	s.mux.HandleFunc("GET /data", s.handleGetAllData)
	s.mux.HandleFunc("GET /data/{key}", s.handleGetByKey)
	s.mux.HandleFunc("POST /data", s.handlePostData)
	s.mux.HandleFunc("DELETE /data/{key}", s.handleDeleteByKey)
	s.mux.HandleFunc("GET /stats", s.handleStats)

	return s
}

func (s *Server) Requests() int64 {
	return s.requests.Load()
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		s.mux.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, model.ErrorResponse{Error: msg})
}

func (s *Server) handleGetAllData(w http.ResponseWriter, r *http.Request) {
	data := s.store.Snapshot()
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) handleGetByKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	data, ok := s.store.Get(key)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("key %s not found", key))
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: data})
}

func (s *Server) handlePostData(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var pair model.Pair
	if err := json.NewDecoder(r.Body).Decode(&pair); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if pair.Key == "" || pair.Value == "" {
		writeError(w, http.StatusBadRequest, "Keys and values are required")
		return
	}
	s.store.Set(pair.Key, pair.Value)
	writeJSON(w, http.StatusCreated, pair)
}

func (s *Server) handleDeleteByKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !s.store.Delete(key) {
		writeError(w, http.StatusNotFound, fmt.Sprintf("key %s not found", key))
		return
	}
	writeJSON(w, http.StatusOK, model.DeleteResponse{Deleted: key})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	uptime := int64(time.Since(s.startTime).Seconds())
	stats := model.StatsResponse{Requests: s.requests.Load(), Keys: int64(s.store.Len()), UptimeSeconds: uptime}
	writeJSON(w, http.StatusOK, stats)
}
