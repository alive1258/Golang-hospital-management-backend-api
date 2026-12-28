package appointments

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "hospital-management-api/internal/shared/errors"
	"hospital-management-api/internal/shared/pagination"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(req CreateRequest) (*Appointment, error) {
	patientID, err := uuid.Parse(req.PatientID)
	if err != nil {
		return nil, apperrors.New("VALIDATION_ERROR", "Invalid patient id", 422)
	}
	doctorID, err := uuid.Parse(req.DoctorID)
	if err != nil {
		return nil, apperrors.New("VALIDATION_ERROR", "Invalid doctor id", 422)
	}
	if req.AppointmentDate.Before(time.Now().UTC()) {
		return nil, apperrors.New("PAST_DATE", "Cannot book an appointment in the past", 400)
	}
	dur := req.DurationMinutes
	if dur == 0 {
		dur = 30
	}

	var created *Appointment
	err = s.repo.DB().Transaction(func(tx *gorm.DB) error {
		doctorConflict, err := s.repo.HasDoctorConflict(tx, doctorID, req.AppointmentDate, dur, uuid.Nil)
		if err != nil {
			return err
		}
		if doctorConflict {
			return apperrors.New("DOCTOR_CONFLICT", "Doctor already has an appointment at this time", 409)
		}
		patientConflict, err := s.repo.HasPatientConflict(tx, patientID, req.AppointmentDate, dur, uuid.Nil)
		if err != nil {
			return err
		}
		if patientConflict {
			return apperrors.New("PATIENT_CONFLICT", "Patient already has an appointment at this time", 409)
		}

		a := &Appointment{
			PatientID:       patientID,
			DoctorID:        doctorID,
			AppointmentDate: req.AppointmentDate,
			DurationMinutes: dur,
			Status:          StatusPending,
			Reason:          req.Reason,
		}
		if err := tx.Create(a).Error; err != nil {
			return err
		}
		created = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Service) List(params pagination.Params, filters map[string]interface{}) ([]Appointment, pagination.Meta, error) {
	list, total, err := s.repo.FindAll(params.Offset(), params.Limit, filters)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return list, pagination.BuildMeta(params, total), nil
}

func (s *Service) Get(id uuid.UUID) (*Appointment, error) {
	a, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, apperrors.ErrNotFound
	}
	return a, nil
}

func (s *Service) UpdateStatus(id uuid.UUID, status string) (*Appointment, error) {
	valid := map[string]bool{
		StatusPending: true, StatusConfirmed: true, StatusCheckedIn: true,
		StatusInProgress: true, StatusCompleted: true, StatusCancelled: true, StatusNoShow: true,
	}
	if !valid[status] {
		return nil, apperrors.New("INVALID_STATUS", "Invalid appointment status", 422)
	}
	a, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	a.Status = status
	if err := s.repo.Update(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) Cancel(id uuid.UUID) (*Appointment, error) {
	return s.UpdateStatus(id, StatusCancelled)
}

func (s *Service) Reschedule(id uuid.UUID, newDate time.Time) (*Appointment, error) {
	if newDate.Before(time.Now().UTC()) {
		return nil, apperrors.New("PAST_DATE", "Cannot reschedule to a past date", 400)
	}
	a, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	err = s.repo.DB().Transaction(func(tx *gorm.DB) error {
		conflict, err := s.repo.HasDoctorConflict(tx, a.DoctorID, newDate, a.DurationMinutes, a.ID)
		if err != nil {
			return err
		}
		if conflict {
			return apperrors.New("DOCTOR_CONFLICT", "Doctor already has an appointment at this time", 409)
		}
		a.AppointmentDate = newDate
		a.Status = StatusPending
		return tx.Save(a).Error
	})
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) Update(id uuid.UUID, req UpdateRequest) (*Appointment, error) {
	a, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if req.AppointmentDate != nil {
		a.AppointmentDate = *req.AppointmentDate
	}
	if req.DurationMinutes != nil {
		a.DurationMinutes = *req.DurationMinutes
	}
	if req.Reason != "" {
		a.Reason = req.Reason
	}
	if req.Notes != "" {
		a.Notes = req.Notes
	}
	if err := s.repo.Update(a); err != nil {
		return nil, err
	}
	return a, nil
}

var ErrNotImplemented = errors.New("not implemented")