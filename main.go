package main

import (
	"context"
	"log"

	"github.com/Wasay1567/auditlog-microservice/config"
	"github.com/Wasay1567/auditlog-microservice/internal/audit"
	"github.com/gofiber/fiber"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	app := fiber.New()

	repo := audit.NewPgxRepo(pool)
	handler := audit.NewHandler(repo)

	api := app.Group("/api")
	v1 := api.Group("/v1")

	v1.Get("/logs/user/:user_id", handler.GetLogsByUserID)
	v1.Get("/logs/action/:action", handler.GetLogsByAction)
	v1.Get("/logs/time-range", handler.GetLogsByTimeRange)

	app.Listen(cfg.Port)
	log.Println("Server listening on port", cfg.Port)
}
