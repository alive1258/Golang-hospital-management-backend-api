package doctors

import (
	"github.com/google/uuid"

	apperrors "hospital-management-api/internal/shared/errors"
	"hospital-management-api/internal/shared/pagination"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(req CreateRequest) (*Doctor, error) {
	deptID := uuid.Nil
	if req.DepartmentID != "" {
		if id, err := uuid.Parse(req.DepartmentID); err == nil {
			deptID = id
		}
	}
	d := &Doctor{
		FullName:        req.FullName,
		Email:           req.Email,
		Phone:           req.Phone,
		Specialization:  req.Specialization,
		DepartmentID:    deptID,
		Qualification:   req.Qualification,
		Experience:      req.Experience,
		LicenseNumber:   req.LicenseNumber,
		ConsultationFee: req.ConsultationFee,
		IsAvailable:     true,
		IsActive:        true,
	}
	if err := s.repo.Create(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) List(params pagination.Params, search string) ([]Doctor, pagination.Meta, error) {
	list, total, err := s.repo.FindAll(params.Offset(), params.Limit, search)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return list, pagination.BuildMeta(params, total), nil
}

func (s *Service) Get(id uuid.UUID) (*Doctor, error) {
	d, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, apperrors.ErrNotFound
	}
	return d, nil
}

func (s *Service) Update(id uuid.UUID, req UpdateRequest) (*Doctor, error) {
	d, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if req.FullName != "" {
		d.FullName = req.FullName
	}
	if req.Phone != "" {
		d.Phone = req.Phone
	}
	if req.Specialization != "" {
		d.Specialization = req.Specialization
	}
	if req.DepartmentID != "" {
		if id, err := uuid.Parse(req.DepartmentID); err == nil {
			d.DepartmentID = id
		}
	}
	if req.Qualification != "" {
		d.Qualification = req.Qualification
	}
	if req.Experience != nil {
		d.Experience = *req.Experience
	}
	if req.ConsultationFee != nil {
		d.ConsultationFee = *req.ConsultationFee
	}
	if req.IsAvailable != nil {
		d.IsAvailable = *req.IsAvailable
	}
	if err := s.repo.Update(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) Delete(id uuid.UUID) error {
	if _, err := s.Get(id); err != nil {
		return err
	}
	return s.repo.Deactivate(id)
}

func (s *Service) Schedules(doctorID uuid.UUID) ([]DoctorSchedule, error) {
	if _, err := s.Get(doctorID); err != nil {
		return nil, err
	}
	return s.repo.FindSchedules(doctorID)
}

func (s *Service) AddSchedule(doctorID uuid.UUID, req ScheduleRequest) (*DoctorSchedule, error) {
	if _, err := s.Get(doctorID); err != nil {
		return nil, err
	}
	slot := req.SlotMinutes
	if slot == 0 {
		slot = 30
	}
	sched := &DoctorSchedule{
		DoctorID:    doctorID,
		DayOfWeek:   req.DayOfWeek,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		SlotMinutes: slot,
		IsActive:    true,
	}
	if err := s.repo.CreateSchedule(sched); err != nil {
		return nil, err
	}
	return sched, nil
}