package http

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"ap2_assignment1/internal/appointment/model"
	"ap2_assignment1/internal/appointment/usecase"
)

type Handler struct {
	uc *usecase.AppointmentUseCase
}

func NewHandler(uc *usecase.AppointmentUseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Register(r *gin.Engine) {
	r.POST("/appointments", h.CreateAppointment)
	r.GET("/appointments/:id", h.GetAppointmentByID)
	r.GET("/appointments", h.ListAppointments)
	r.PATCH("/appointments/:id/status", h.UpdateAppointmentStatus)
}

func (h *Handler) CreateAppointment(c *gin.Context) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		DoctorID    string `json:"doctor_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
		return
	}

	created, err := h.uc.Create(c.Request.Context(), model.Appointment{
		Title:       req.Title,
		Description: req.Description,
		DoctorID:    req.DoctorID,
	})
	if err != nil {
		if errors.Is(err, usecase.ErrDoctorServiceUnavailable) {
			log.Printf("doctor service failure during appointment creation: %v", err)
		}
		switch {
		case errors.Is(err, usecase.ErrTitleRequired), errors.Is(err, usecase.ErrDoctorIDRequired), errors.Is(err, usecase.ErrDoctorNotFound):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrDoctorServiceUnavailable):
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "cannot validate doctor: doctor service is unavailable"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) GetAppointmentByID(c *gin.Context) {
	id := c.Param("id")
	appointment, ok, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "appointment not found"})
		return
	}
	c.JSON(http.StatusOK, appointment)
}

func (h *Handler) ListAppointments(c *gin.Context) {
	appointments, err := h.uc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, appointments)
}

func (h *Handler) UpdateAppointmentStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status model.Status `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
		return
	}

	updated, err := h.uc.UpdateStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		if errors.Is(err, usecase.ErrDoctorServiceUnavailable) {
			log.Printf("doctor service failure during appointment status update: %v", err)
		}
		switch {
		case errors.Is(err, usecase.ErrInvalidStatus), errors.Is(err, usecase.ErrInvalidStatusTransition), errors.Is(err, usecase.ErrDoctorNotFound):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrAppointmentNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrDoctorServiceUnavailable):
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "cannot validate doctor: doctor service is unavailable"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	c.JSON(http.StatusOK, updated)
}
