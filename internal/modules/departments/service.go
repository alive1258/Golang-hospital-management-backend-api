package departments

import (
	"github.com/google/uuid"

	apperrors "hospital-management-api/internal/shared/errors"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(req CreateRequest) (*Department, error) {
	d := &Department{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
		IsActive:    true,
	}
	if err := s.repo.Create(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) List() ([]Department, error) {
	return s.repo.FindAll()
}

func (s *Service) Get(id uuid.UUID) (*Department, error) {
	d, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, apperrors.ErrNotFound
	}
	return d, nil
}

func (s *Service) Update(id uuid.UUID, req UpdateRequest) (*Department, error) {
	d, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		d.Name = req.Name
	}
	if req.Description != "" {
		d.Description = req.Description
	}
	if req.Capacity != nil {
		d.Capacity = *req.Capacity
	}
	if req.IsActive != nil {
		d.IsActive = *req.IsActive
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
	return s.repo.Delete(id)
}