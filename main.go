package main

import (
	"context"
	"dp2/handlers"
	"dp2/server"
	"dp2/worker"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	srv := server.New()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", handlers.PostData(srv))
	mux.HandleFunc("GET /data", handlers.GetData(srv))
	mux.HandleFunc("DELETE /data/{key}", handlers.DeleteData(srv))
	mux.HandleFunc("GET /stats", handlers.Stats(srv))

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go worker.Start(ctx, srv)

	go func() {
		fmt.Println("Server started on :8080")
		httpServer.ListenAndServe()
	}()

	<-ctx.Done()
	fmt.Println("\nShutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	httpServer.Shutdown(shutdownCtx)

	fmt.Println("Server stopped")
}
