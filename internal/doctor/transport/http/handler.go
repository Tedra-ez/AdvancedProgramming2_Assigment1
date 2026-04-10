package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"ap2_assignment1/internal/doctor/model"
	"ap2_assignment1/internal/doctor/usecase"
)

type Handler struct {
	uc *usecase.DoctorUseCase
}

func NewHandler(uc *usecase.DoctorUseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Register(r *gin.Engine) {
	r.POST("/doctors", h.CreateDoctor)
	r.GET("/doctors/:id", h.GetDoctorByID)
	r.GET("/doctors", h.ListDoctors)
}

func (h *Handler) CreateDoctor(c *gin.Context) {
	var req struct {
		FullName       string `json:"full_name"`
		Specialization string `json:"specialization"`
		Email          string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
		return
	}

	created, err := h.uc.Create(c.Request.Context(), model.Doctor{
		FullName:       req.FullName,
		Specialization: req.Specialization,
		Email:          req.Email,
	})
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrFullNameRequired), errors.Is(err, usecase.ErrEmailRequired), errors.Is(err, usecase.ErrEmailNotUnique):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) GetDoctorByID(c *gin.Context) {
	id := c.Param("id")
	doctor, ok, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "doctor not found"})
		return
	}
	c.JSON(http.StatusOK, doctor)
}

func (h *Handler) ListDoctors(c *gin.Context) {
	doctors, err := h.uc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, doctors)
}
