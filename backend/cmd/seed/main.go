package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nebesa/backend/internal/httpapi"
)

func main() {
	email := flag.String("email", "admin@nebesa.ru", "")
	password := flag.String("password", "ChangeMeInProduction!", "")
	name := flag.String("name", "Администратор", "")
	role := flag.String("role", "superadmin", "admin | manager | superadmin")
	flag.Parse()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL required")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	hash, err := httpapi.HashPassword(*password)
	if err != nil {
		log.Fatal(err)
	}
	_, err = pool.Exec(ctx, `
INSERT INTO admins (email, password_hash, role, name)
VALUES ($1,$2,$3::user_role,$4)
ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash, role = EXCLUDED.role, name = EXCLUDED.name`,
		*email, hash, *role, *name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Admin upserted:", *email)
}
