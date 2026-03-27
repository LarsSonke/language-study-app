package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	"github.com/yourname/german-learning/api/internal/handlers"
	apimiddleware "github.com/yourname/german-learning/api/internal/middleware"
	"github.com/yourname/german-learning/api/internal/repository"
)

func main() {
	// Load .env if present (dev only)
	_ = godotenv.Load()

	db, err := repository.Connect()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	repo := repository.New(db)
	h := handlers.New(repo)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Public routes
	r.Post("/auth/register", h.Register)
	r.Post("/auth/login", h.Login)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok"}`)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(apimiddleware.Auth)

		// Vocabulary
		r.Get("/words", h.ListWords)
		r.Post("/words", h.CreateWord)
		r.Post("/words/generate", h.GenerateWord)
		r.Get("/words/{id}", h.GetWord)
		r.Put("/words/{id}", h.UpdateWord)
		r.Delete("/words/{id}", h.DeleteWord)

		// Spaced repetition reviews
		r.Get("/review", h.GetDueReviews)
		r.Post("/review/{wordID}", h.SubmitReview)

		// Quizzes
		r.Post("/quiz", h.GenerateQuiz)

		// AI analysis (proxied to Python service)
		r.Post("/analysis", h.AnalyzeSentence)

		// Dashboard stats
		r.Get("/dashboard", h.GetDashboard)

		// Analytics & Audit Logging
		r.Get("/analytics/trend", h.GetAnalytics)
		r.Get("/analytics/user", h.GetUserAnalytics)
		r.Get("/audit-log", h.GetAuditLog)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}
