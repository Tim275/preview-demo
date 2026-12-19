package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, "")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(ctx, "CREATE TABLE IF NOT EXISTS visits (at timestamptz NOT NULL DEFAULT now())"); err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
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
	log.Fatal(http.ListenAndServe(":8080", nil))
}
