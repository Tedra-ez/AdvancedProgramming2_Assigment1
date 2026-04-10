package usecase

import (
	"context"
	"errors"
	"strings"

	"ap2_assignment1/internal/doctor/model"
	"ap2_assignment1/internal/doctor/repository"
)

var (
	ErrFullNameRequired = errors.New("full_name is required")
	ErrEmailRequired    = errors.New("email is required")
	ErrEmailNotUnique   = errors.New("email must be unique")
)

type DoctorUseCase struct {
	repo repository.DoctorRepository
}

func NewDoctorUseCase(repo repository.DoctorRepository) *DoctorUseCase {
	return &DoctorUseCase{repo: repo}
}

func (u *DoctorUseCase) Create(ctx context.Context, doctor model.Doctor) (model.Doctor, error) {
	if strings.TrimSpace(doctor.FullName) == "" {
		return model.Doctor{}, ErrFullNameRequired
	}
	if strings.TrimSpace(doctor.Email) == "" {
		return model.Doctor{}, ErrEmailRequired
	}
	exists, err := u.repo.ExistsByEmail(ctx, doctor.Email)
	if err != nil {
		return model.Doctor{}, err
	}
	if exists {
		return model.Doctor{}, ErrEmailNotUnique
	}
	return u.repo.Create(ctx, doctor)
}

func (u *DoctorUseCase) GetByID(ctx context.Context, id string) (model.Doctor, bool, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *DoctorUseCase) List(ctx context.Context) ([]model.Doctor, error) {
	return u.repo.List(ctx)
}
