package main

import (
	"log"
	"net/http"
	"os"

	appointmentapp "ap2_assignment1/internal/appointment/app"
)

func main() {
	doctorURL := os.Getenv("DOCTOR_SERVICE_URL")
	if doctorURL == "" {
		doctorURL = "http://localhost:8081"
	}

	server := appointmentapp.NewServer(":8082", doctorURL)
	log.Println("appointment-service listening on :8082")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("appointment-service failed: %v", err)
	}
}
