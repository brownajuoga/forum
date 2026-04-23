package main

import (
	"fmt"
	"log"
	"net/http"

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/router"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/database"
)

func main() {
	db := database.Connect()
	defer db.Close()

	port := ":8089"
	r := router.NewRoutes(db)

	fmt.Printf("Starting server http://localhost%v\n", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal(err)
	}
}
