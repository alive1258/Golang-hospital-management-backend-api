package medical_records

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

func (s *Service) Create(doctorID uuid.UUID, req CreateRequest) (*MedicalRecord, error) {
	patientID, err := uuid.Parse(req.PatientID)
	if err != nil {
		return nil, apperrors.New("VALIDATION_ERROR", "Invalid patient id", 422)
	}
	apptID := uuid.Nil
	if req.AppointmentID != "" {
		if id, err := uuid.Parse(req.AppointmentID); err == nil {
			apptID = id
		}
	}
	consultDate := req.ConsultationDate
	if consultDate.IsZero() {
		consultDate = nowUTC()
	}
	m := &MedicalRecord{
		PatientID:        patientID,
		DoctorID:         doctorID,
		AppointmentID:    apptID,
		ConsultationDate: consultDate,
		ChiefComplaint:   req.ChiefComplaint,
		Diagnosis:        req.Diagnosis,
		TreatmentPlan:    req.TreatmentPlan,
		Notes:            req.Notes,
		FollowUpDate:     req.FollowUpDate,
	}
	if err := s.repo.Create(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) List(params pagination.Params, patientID uuid.UUID) ([]MedicalRecord, pagination.Meta, error) {
	list, total, err := s.repo.FindAll(params.Offset(), params.Limit, patientID)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return list, pagination.BuildMeta(params, total), nil
}

func (s *Service) Get(id uuid.UUID) (*MedicalRecord, error) {
	m, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, apperrors.ErrNotFound
	}
	return m, nil
}

func (s *Service) Update(id uuid.UUID, req UpdateRequest) (*MedicalRecord, error) {
	m, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if req.ChiefComplaint != "" {
		m.ChiefComplaint = req.ChiefComplaint
	}
	if req.Diagnosis != "" {
		m.Diagnosis = req.Diagnosis
	}
	if req.TreatmentPlan != "" {
		m.TreatmentPlan = req.TreatmentPlan
	}
	if req.Notes != "" {
		m.Notes = req.Notes
	}
	if req.FollowUpDate != nil {
		m.FollowUpDate = req.FollowUpDate
	}
	if err := s.repo.Update(m); err != nil {
		return nil, err
	}
	return m, nil
}

func nowUTC() (t time.Time) { return time.Now().UTC() }