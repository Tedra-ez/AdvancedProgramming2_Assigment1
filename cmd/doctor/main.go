package main

import (
	"log"
	"net/http"

	doctorapp "ap2_assignment1/internal/doctor/app"
)

func main() {
	server := doctorapp.NewServer(":8081")
	log.Println("doctor-service listening on :8081")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("doctor-service failed: %v", err)
	}
}
