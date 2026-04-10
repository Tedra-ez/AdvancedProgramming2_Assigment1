package app

import (
	"net/http"

	"github.com/gin-gonic/gin"

	doctorhttp "ap2_assignment1/internal/doctor/transport/http"
	"ap2_assignment1/internal/doctor/repository"
	"ap2_assignment1/internal/doctor/usecase"
)

func NewServer(addr string) *http.Server {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	repo := repository.NewInMemoryDoctorRepository()
	uc := usecase.NewDoctorUseCase(repo)
	handler := doctorhttp.NewHandler(uc)
	handler.Register(r)

	return &http.Server{
		Addr:    addr,
		Handler: r,
	}
}
