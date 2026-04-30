package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/binn/nft-marketplace-api/internal/auth"
	"github.com/binn/nft-marketplace-api/internal/handler"
	"github.com/binn/nft-marketplace-api/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/marketplace?sslmode=disable")
	jwtSecret := env("JWT_SECRET", "dev-only-not-secret")

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	st := store.New(pool)
	signer := auth.NewSigner([]byte(jwtSecret), 24*time.Hour)
	h := handler.New(st, signer)

	addr := env("ADDR", ":8080")
	log.Printf("nft-marketplace-api listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, h.Router()))
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
