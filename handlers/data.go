package handlers

import (
	"dp2/server"
	"encoding/json"
	"net/http"
)

// POST /data
func PostData(s *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.Mu.Lock()
		s.Requests++
		defer s.Mu.Unlock()

		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		for k, v := range payload {
			s.Data[k] = v
		}

		w.WriteHeader(http.StatusCreated)
	}
}

// GET /data
func GetData(s *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.Mu.Lock()
		s.Requests++
		defer s.Mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.Data)
	}
}

// DELETE /data/{key}
func DeleteData(s *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.Mu.Lock()
		s.Requests++
		defer s.Mu.Unlock()

		key := r.PathValue("key")
		if _, ok := s.Data[key]; !ok {
			http.Error(w, "Key not found", http.StatusNotFound)
			return
		}

		delete(s.Data, key)
		w.WriteHeader(http.StatusNoContent)
	}
}
