package app

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ap2_assignment1/internal/appointment/client"
	"ap2_assignment1/internal/appointment/repository"
	appointmenthttp "ap2_assignment1/internal/appointment/transport/http"
	"ap2_assignment1/internal/appointment/usecase"
)

func NewServer(addr, doctorServiceURL string) *http.Server {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	repo := repository.NewInMemoryAppointmentRepository()
	doctorClient := client.NewRESTDoctorClient(doctorServiceURL, 2*time.Second)
	uc := usecase.NewAppointmentUseCase(repo, doctorClient)
	handler := appointmenthttp.NewHandler(uc)
	handler.Register(r)

	return &http.Server{
		Addr:    addr,
		Handler: r,
	}
}
