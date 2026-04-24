package main

import (
    "log"
    "net/http"
    
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/router"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/database"
 )

func main() {
    db := database.Connect()
    defer db.Close()

    r := router.NewRoutes(db)

    log.Println("Server starting on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}
