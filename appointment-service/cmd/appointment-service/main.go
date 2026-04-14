package main

import (
	"log"
	"os"

	appointmentapp "appointment-service/app"
)

func main() {
	doctorAddr := os.Getenv("DOCTOR_SERVICE_ADDR")
	if doctorAddr == "" {
		doctorAddr = "localhost:50051"
	}

	server, lis, closeDoctorClient, err := appointmentapp.NewServer(":50052", doctorAddr)
	if err != nil {
		log.Fatalf("appointment-service setup failed: %v", err)
	}
	defer closeDoctorClient()

	log.Println("appointment-service gRPC listening on :50052")
	if err := server.Serve(lis); err != nil {
		log.Fatalf("appointment-service failed: %v", err)
	}
}
