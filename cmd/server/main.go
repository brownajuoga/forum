package main

import (
    "log"
    "net/http"
    
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/handlers"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/router"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/database"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

func main() {
    // Initialize database
    if err := database.Init(); err != nil {
        log.Fatal("Failed to initialize database:", err)
    }
    defer database.Close()
    
    // Initialize repositories
    userRepo := repositories.NewUserRepository(database.DB)
    sessionRepo := repositories.NewSessionRepository(database.DB)
    
    // Initialize services
    authService := services.NewAuthService(userRepo, sessionRepo)
    
    // Initialize handlers
    authHandler := handlers.NewAuthHandler(authService)
    
    // Setup routes
    r := router.NewRoutes(authHandler)
    
    // Start server
    port := ":8080"
    log.Printf("Server starting on http://localhost%s", port)
    if err := http.ListenAndServe(port, r); err != nil {
        log.Fatal(err)
    }
}