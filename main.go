package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/d0kus/assignment2/internal/server"
	"github.com/d0kus/assignment2/internal/store"
	"github.com/d0kus/assignment2/internal/worker"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.NewServer(st)
	w := worker.NewWorker(5*time.Second, srv.Requests, st.Len)

	w.Start()

	httpServer := &http.Server{Addr: ":8080", Handler: srv.Handler()}

	go func() {
		fmt.Println("server started on port 8080")
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	fmt.Println("server shutting down")
	w.Stop()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}

	fmt.Println("server shut down")
}
