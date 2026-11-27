package main

import (
	"context"
	"database/sql"
	"fss/internal/repository/filesystem"
	"fss/internal/repository/postgres"
	"fss/internal/service"
	transport "fss/internal/transport/http"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for {
		if err = db.PingContext(ctx); err == nil {
			break
		}
		if ctx.Err() != nil {
			log.Fatalf("database unavailable: %v", err)
		}
		time.Sleep(time.Second)
	}
	schema, err := os.ReadFile("resources/schema.sql")
	if err != nil {
		log.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, string(schema)); err != nil {
		log.Fatal(err)
	}
	dir := envOr("UPLOAD_DIR", "uploads")
	if err = os.MkdirAll(dir, 0750); err != nil {
		log.Fatal(err)
	}
	svc := service.New(postgres.New(db), filesystem.New(dir))
	srv := &http.Server{Addr: ":" + envOr("PORT", "8080"), Handler: transport.New(svc, os.DirFS(".")), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
