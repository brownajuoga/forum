package main

import (
    "log"
    "net/http"
    
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/Handlers"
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
    
    log.Println("Database connected successfully")
    
    // Initialize repositories
    log.Println("Creating user repository...")
    userRepo := repositories.NewUserRepository(database.DB)
    if userRepo == nil {
        log.Fatal("Failed to create user repository")
    }
    
    log.Println("Creating session repository...")
    sessionRepo := repositories.NewSessionRepository(database.DB)
    if sessionRepo == nil {
        log.Fatal("Failed to create session repository")
    }
    
    // Initialize services
    log.Println("Creating auth service...")
    authService := services.NewAuthService(userRepo, sessionRepo)
    if authService == nil {
        log.Fatal("Failed to create auth service")
    }
    
    // Initialize handlers
    log.Println("Creating auth handler...")
    authHandler := handlers.NewAuthHandler(authService)
    if authHandler == nil {
        log.Fatal("Failed to create auth handler")
    }
    
    // Setup routes
    log.Println("Setting up routes...")
    r := router.NewRoutes(authHandler)
    
    // Start server
    port := ":8080"
    log.Printf("Server starting on http://localhost%s", port)
    if err := http.ListenAndServe(port, r); err != nil {
        log.Fatal(err)
    }
}