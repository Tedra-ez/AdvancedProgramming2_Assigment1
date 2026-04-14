package app

import (
	"net"

	doctorgrpc "doctor-service/internal/transport/grpc"
	doctorpb "doctor-service/proto"
	"google.golang.org/grpc"

	"doctor-service/internal/repository"
	"doctor-service/internal/usecase"
)

func NewServer(addr string) (*grpc.Server, net.Listener, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, err
	}

	repo := repository.NewInMemoryDoctorRepository()
	uc := usecase.NewDoctorUseCase(repo)
	handler := doctorgrpc.NewHandler(uc)

	server := grpc.NewServer()
	doctorpb.RegisterDoctorServiceServer(server, handler)

	return server, lis, nil
}
