package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	// connects lazily, a missing database only keeps the pod unready
	db, err := pgxpool.New(ctx, "")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var ready atomic.Bool
	go func() {
		for wait := time.Second; ; wait = min(wait*2, 30*time.Second) {
			_, err := db.Exec(ctx, "CREATE TABLE IF NOT EXISTS visits (at timestamptz NOT NULL DEFAULT now())")
			if err == nil {
				ready.Store(true)
				return
			}
			log.Printf("database not ready, retry in %s: %v", wait, err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
		}
	}()

	http.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() || db.Ping(r.Context()) != nil {
			http.Error(w, "database unreachable", http.StatusServiceUnavailable)
		}
	})
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var visits int
		err := db.QueryRow(r.Context(), "WITH v AS (INSERT INTO visits DEFAULT VALUES) SELECT count(*) + 1 FROM visits").Scan(&visits)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "%s\nvisits: %d\n", os.Getenv("IMAGE"), visits)
	})

	srv := &http.Server{Addr: ":8080", ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
