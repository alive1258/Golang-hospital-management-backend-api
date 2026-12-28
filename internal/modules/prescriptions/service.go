package prescriptions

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

func (s *Service) Create(doctorID uuid.UUID, req CreateRequest) (*Prescription, error) {
	patientID, err := uuid.Parse(req.PatientID)
	if err != nil {
		return nil, apperrors.New("VALIDATION_ERROR", "Invalid patient id", 422)
	}
	recordID := uuid.Nil
	if req.RecordID != "" {
		if id, err := uuid.Parse(req.RecordID); err == nil {
			recordID = id
		}
	}
	p := &Prescription{
		PatientID: patientID,
		DoctorID:  doctorID,
		RecordID:  recordID,
		Notes:     req.Notes,
		IssuedAt:  time.Now().UTC(),
	}
	for _, it := range req.Items {
		medID := uuid.Nil
		if it.MedicineID != "" {
			if id, err := uuid.Parse(it.MedicineID); err == nil {
				medID = id
			}
		}
		p.Items = append(p.Items, PrescriptionItem{
			MedicineID:   medID,
			MedicineName: it.MedicineName,
			Dosage:       it.Dosage,
			Frequency:    it.Frequency,
			DurationDays: it.DurationDays,
			Instructions: it.Instructions,
		})
	}
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) List(params pagination.Params, patientID uuid.UUID) ([]Prescription, pagination.Meta, error) {
	list, total, err := s.repo.FindAll(params.Offset(), params.Limit, patientID)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return list, pagination.BuildMeta(params, total), nil
}

func (s *Service) Get(id uuid.UUID) (*Prescription, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, apperrors.ErrNotFound
	}
	return p, nil
}

func (s *Service) Update(id uuid.UUID, notes string) (*Prescription, error) {
	p, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if notes != "" {
		p.Notes = notes
	}
	if err := s.repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}