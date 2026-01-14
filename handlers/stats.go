package handlers

import (
	"dp2/server"
	"encoding/json"
	"net/http"
)

func Stats(s *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.Mu.Lock()
		defer s.Mu.Unlock()

		stats := map[string]int{
			"total_requests": s.Requests,
			"data_size":      len(s.Data),
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	}
}
