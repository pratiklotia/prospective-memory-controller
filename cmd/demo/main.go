package main

import (
	"log"
	"net/http"

	"prospective-memory-controller/internal/web"
)

func main() {
	handler := web.NewServer()
	log.Println("Prospective Memory Controller running at http://localhost:5173")
	if err := http.ListenAndServe(":5173", handler); err != nil {
		log.Fatal(err)
	}
}
