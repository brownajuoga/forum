package main

import (
	"net/http"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/router"
	"fmt"
	"log"
)

func main() {
	port := ":8080"
	r := router.NewRoutes()

	fmt.Printf("Starting server http://localhost%v\n", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal(err)
	}
}