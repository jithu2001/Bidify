package main

import (
	"antique_repute/config"
	"antique_repute/db"
	"antique_repute/handlers"
	"antique_repute/middleware"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	if err := db.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Get database instance
	database := db.GetDB()

	// Create router
	router := mux.NewRouter()

	// Create handlers
	userHandler := handlers.NewUserHandler(database, cfg)
	projectHandler := handlers.NewProjectHandler(database)
	bidHandler := handlers.NewBidHandler(database)

	// Public routes (no authentication required)
	publicRouter := router.PathPrefix("/api/v1").Subrouter()
	publicRouter.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Bidding system API server is running!")
	})

	// User routes (some public, some protected)
	userRouter := publicRouter.PathPrefix("/users").Subrouter()
	userRouter.HandleFunc("/signup", userHandler.Signup).Methods("POST")
	userRouter.HandleFunc("/login", userHandler.Login).Methods("POST")
	userRouter.HandleFunc("/logout", userHandler.Logout).Methods("POST")

	// Protected routes (authentication required)
	protectedRouter := publicRouter.PathPrefix("").Subrouter()
	protectedRouter.Use(middleware.AuthMiddleware(cfg, database))

	// User protected routes
	protectedRouter.HandleFunc("/users/profile", userHandler.GetProfile).Methods("GET")

	// Project routes
	projectRouter := protectedRouter.PathPrefix("/projects").Subrouter()
	projectRouter.HandleFunc("", projectHandler.CreateProject).Methods("POST")
	projectRouter.HandleFunc("/user", projectHandler.GetUserProjects).Methods("GET")
	projectRouter.HandleFunc("/{id}", projectHandler.GetProject).Methods("GET")

	// Bid routes
	bidRouter := protectedRouter.PathPrefix("/bids").Subrouter()
	bidRouter.HandleFunc("", bidHandler.CreateBid).Methods("POST")
	bidRouter.HandleFunc("/user", bidHandler.GetUserBids).Methods("GET")
	bidRouter.HandleFunc("/{id}", bidHandler.GetBid).Methods("GET")

	// Public project listing (with optional auth for personalized results)
	publicProjectRouter := publicRouter.PathPrefix("/projects").Subrouter()
	publicProjectRouter.Use(middleware.OptionalAuthMiddleware(cfg, database))
	publicProjectRouter.HandleFunc("", projectHandler.GetProjects).Methods("GET")
	publicProjectRouter.HandleFunc("/{id}/bids", bidHandler.GetProjectBids).Methods("GET")

	// Public bid listing
	publicBidRouter := publicRouter.PathPrefix("/bids").Subrouter()
	publicBidRouter.Use(middleware.OptionalAuthMiddleware(cfg, database))
	publicBidRouter.HandleFunc("", bidHandler.GetBids).Methods("GET")

	// CORS middleware
	corsHandler := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}

	// Apply CORS middleware
	handler := corsHandler(router)

	port := ":" + cfg.Server.Port
	fmt.Printf("Server starting at http://localhost%s\n", port)
	fmt.Printf("API endpoints available at http://localhost%s/api/v1\n", port)

	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
