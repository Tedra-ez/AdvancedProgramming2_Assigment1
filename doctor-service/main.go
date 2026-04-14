package main

import (
	"log"

	doctorapp "doctor-service/app"
)

func main() {
	server, lis, err := doctorapp.NewServer(":50051")
	if err != nil {
		log.Fatalf("doctor-service setup failed: %v", err)
	}

	log.Println("doctor-service gRPC listening on :50051")
	if err := server.Serve(lis); err != nil {
		log.Fatalf("doctor-service failed: %v", err)
	}
}
