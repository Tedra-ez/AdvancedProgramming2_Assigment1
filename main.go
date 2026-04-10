package main

import (
	"log"
	"net/http"

	appointmentapp "ap2_assignment1/internal/appointment/app"
	doctorapp "ap2_assignment1/internal/doctor/app"
)

func main() {
	doctorServer := doctorapp.NewServer(":8081")
	appointmentServer := appointmentapp.NewServer(":8082", "http://localhost:8081")

	go func() {
		log.Println("doctor-service listening on :8081")
		if err := doctorServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("doctor-service failed: %v", err)
		}
	}()

	go func() {
		log.Println("appointment-service listening on :8082")
		if err := appointmentServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("appointment-service failed: %v", err)
		}
	}()

	select {}
}
