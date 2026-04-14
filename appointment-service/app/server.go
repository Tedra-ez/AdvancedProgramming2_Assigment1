package app

import (
	"net"
	"time"

	"appointment-service/internal/client"
	"appointment-service/internal/repository"
	appointmentgrpc "appointment-service/internal/transport/grpc"
	"appointment-service/internal/usecase"
	appointmentpb "appointment-service/proto"
	"google.golang.org/grpc"
)

func NewServer(addr, doctorServiceAddr string) (*grpc.Server, net.Listener, func() error, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, nil, err
	}

	repo := repository.NewInMemoryAppointmentRepository()
	doctorClient, err := client.NewGRPCDoctorClient(doctorServiceAddr, 2*time.Second)
	if err != nil {
		_ = lis.Close()
		return nil, nil, nil, err
	}
	uc := usecase.NewAppointmentUseCase(repo, doctorClient)
	handler := appointmentgrpc.NewHandler(uc)

	server := grpc.NewServer()
	appointmentpb.RegisterAppointmentServiceServer(server, handler)

	return server, lis, doctorClient.Close, nil
}
