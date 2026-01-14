package worker

import (
	"context"
	"dp2/server"
	"fmt"
	"time"
)

func Start(ctx context.Context, s *server.Server) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.Mu.Lock()
			fmt.Printf(
				"[Worker] Requests: %d | Database size: %d\n",
				s.Requests,
				len(s.Data),
			)
			s.Mu.Unlock()

		case <-ctx.Done():
			fmt.Println("[Worker] stopped")
			return
		}
	}
}
