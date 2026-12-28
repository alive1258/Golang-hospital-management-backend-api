package laboratory

import (
	"time"

	"github.com/google/uuid"

	apperrors "hospital-management-api/internal/shared/errors"
	"hospital-management-api/internal/shared/pagination"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(doctorID uuid.UUID, req CreateRequest) (*LabTest, error) {
	patientID, err := uuid.Parse(req.PatientID)
	if err != nil {
		return nil, apperrors.New("VALIDATION_ERROR", "Invalid patient id", 422)
	}
	t := &LabTest{
		PatientID:   patientID,
		DoctorID:    doctorID,
		TestName:    req.TestName,
		Status:      StatusRequested,
		RequestedAt: time.Now().UTC(),
	}
	if err := s.repo.Create(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) List(params pagination.Params, patientID uuid.UUID) ([]LabTest, pagination.Meta, error) {
	list, total, err := s.repo.FindAll(params.Offset(), params.Limit, patientID)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return list, pagination.BuildMeta(params, total), nil
}

func (s *Service) Get(id uuid.UUID) (*LabTest, error) {
	t, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, apperrors.ErrNotFound
	}
	return t, nil
}

func (s *Service) UpdateStatus(id uuid.UUID, status string) (*LabTest, error) {
	valid := map[string]bool{
		StatusRequested: true, StatusInProgress: true, StatusCompleted: true, StatusCancelled: true,
	}
	if !valid[status] {
		return nil, apperrors.New("INVALID_STATUS", "Invalid lab status", 422)
	}
	t, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	t.Status = status
	if err := s.repo.Update(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) AddResult(id uuid.UUID, req ResultRequest) (*LabResult, error) {
	t, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	res := &LabResult{
		LabTestID:      t.ID,
		ResultValue:    req.ResultValue,
		ReferenceRange: req.ReferenceRange,
		ReportURL:      req.ReportURL,
		Notes:          req.Notes,
	}
	if err := s.repo.CreateResult(res); err != nil {
		return nil, err
	}
	t.Status = StatusCompleted
	_ = s.repo.Update(t)
	return res, nil
}