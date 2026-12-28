package patients

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	apperrors "hospital-management-api/internal/shared/errors"
	"hospital-management-api/internal/shared/pagination"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(req CreateRequest) (*Patient, error) {
	regNum := fmt.Sprintf("PT-%d-%s", time.Now().Year(), uuid.NewString()[:8])
	p := &Patient{
		RegistrationNumber: regNum,
		FullName:           req.FullName,
		Email:              req.Email,
		Phone:              req.Phone,
		DateOfBirth:        req.DateOfBirth,
		Gender:             req.Gender,
		BloodGroup:         req.BloodGroup,
		Address:            req.Address,
		EmergencyContact:   req.EmergencyContact,
		MedicalHistory:     req.MedicalHistory,
		IsActive:           true,
	}
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) List(params pagination.Params, search string) ([]Patient, pagination.Meta, error) {
	list, total, err := s.repo.FindAll(params.Offset(), params.Limit, search)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return list, pagination.BuildMeta(params, total), nil
}

func (s *Service) Get(id uuid.UUID) (*Patient, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, apperrors.ErrNotFound
	}
	return p, nil
}

func (s *Service) Update(id uuid.UUID, req UpdateRequest) (*Patient, error) {
	p, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if req.FullName != "" {
		p.FullName = req.FullName
	}
	if req.Email != "" {
		p.Email = req.Email
	}
	if req.Phone != "" {
		p.Phone = req.Phone
	}
	if req.BloodGroup != "" {
		p.BloodGroup = req.BloodGroup
	}
	if req.Address != "" {
		p.Address = req.Address
	}
	if req.EmergencyContact != "" {
		p.EmergencyContact = req.EmergencyContact
	}
	if req.MedicalHistory != "" {
		p.MedicalHistory = req.MedicalHistory
	}
	if err := s.repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Delete(id uuid.UUID) error {
	if _, err := s.Get(id); err != nil {
		return err
	}
	return s.repo.Deactivate(id)
}