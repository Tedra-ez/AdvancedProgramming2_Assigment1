package usecase

import (
	"context"
	"errors"
	"strings"

	"ap2_assignment1/internal/appointment/client"
	"ap2_assignment1/internal/appointment/model"
	"ap2_assignment1/internal/appointment/repository"
)

var (
	ErrTitleRequired             = errors.New("title is required")
	ErrDoctorIDRequired          = errors.New("doctor_id is required")
	ErrDoctorNotFound            = errors.New("doctor does not exist")
	ErrDoctorServiceUnavailable  = errors.New("doctor service is unavailable")
	ErrInvalidStatus             = errors.New("invalid status: allowed values are new, in_progress, done")
	ErrAppointmentNotFound       = errors.New("appointment not found")
	ErrInvalidStatusTransition   = errors.New("status transition from done to new is not allowed")
)

type AppointmentUseCase struct {
	repo         repository.AppointmentRepository
	doctorClient client.DoctorClient
}

func NewAppointmentUseCase(repo repository.AppointmentRepository, doctorClient client.DoctorClient) *AppointmentUseCase {
	return &AppointmentUseCase{
		repo:         repo,
		doctorClient: doctorClient,
	}
}

func (u *AppointmentUseCase) Create(ctx context.Context, appointment model.Appointment) (model.Appointment, error) {
	if strings.TrimSpace(appointment.Title) == "" {
		return model.Appointment{}, ErrTitleRequired
	}
	if strings.TrimSpace(appointment.DoctorID) == "" {
		return model.Appointment{}, ErrDoctorIDRequired
	}

	exists, err := u.doctorClient.Exists(ctx, appointment.DoctorID)
	if err != nil {
		return model.Appointment{}, ErrDoctorServiceUnavailable
	}
	if !exists {
		return model.Appointment{}, ErrDoctorNotFound
	}

	appointment.Status = model.StatusNew
	return u.repo.Create(ctx, appointment)
}

func (u *AppointmentUseCase) GetByID(ctx context.Context, id string) (model.Appointment, bool, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *AppointmentUseCase) List(ctx context.Context) ([]model.Appointment, error) {
	return u.repo.List(ctx)
}

func (u *AppointmentUseCase) UpdateStatus(ctx context.Context, id string, status model.Status) (model.Appointment, error) {
	if !model.IsValidStatus(status) {
		return model.Appointment{}, ErrInvalidStatus
	}
	current, ok, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return model.Appointment{}, err
	}
	if !ok {
		return model.Appointment{}, ErrAppointmentNotFound
	}
	if current.Status == model.StatusDone && status == model.StatusNew {
		return model.Appointment{}, ErrInvalidStatusTransition
	}

	exists, err := u.doctorClient.Exists(ctx, current.DoctorID)
	if err != nil {
		return model.Appointment{}, ErrDoctorServiceUnavailable
	}
	if !exists {
		return model.Appointment{}, ErrDoctorNotFound
	}

	updated, ok, err := u.repo.UpdateStatus(ctx, id, status)
	if err != nil {
		return model.Appointment{}, err
	}
	if !ok {
		return model.Appointment{}, ErrAppointmentNotFound
	}
	return updated, nil
}
