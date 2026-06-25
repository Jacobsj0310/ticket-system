package main

import (
	"log"
	"net/http"
	"os"

	"ticket-system/handlers"
	"ticket-system/middleware"
	"ticket-system/repository"
	"ticket-system/utils"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file. Ignore error if it doesn't exist (e.g. in docker or cloud envs)
	if err := godotenv.Load(); err != nil {
		log.Println("Info: No .env file found, using system environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DATABASE_URL")
	if dbPath == "" {
		dbPath = "db/tickets.db"
	}

	// Initialize Database
	db, err := repository.InitDB(dbPath)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close()

	r := chi.NewRouter()

	// Standard middlewares
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)

	// Public Endpoints
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		utils.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Post("/auth/register", handlers.RegisterHandler)
	r.Post("/auth/login", handlers.LoginHandler)

	// Authenticated Endpoints
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)

		r.Post("/tickets", handlers.CreateTicketHandler)
		r.Get("/tickets", handlers.ListTicketsHandler)
		r.Get("/tickets/{id}", handlers.GetTicketHandler)
		r.Patch("/tickets/{id}/status", handlers.UpdateTicketStatusHandler)
	})

	log.Printf("Server is starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("HTTP server execution failed: %v", err)
	}
}
