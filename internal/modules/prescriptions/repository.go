package prescriptions

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(p *Prescription) error {
	return r.db.Create(p).Error
}

func (r *Repository) FindAll(offset, limit int, patientID uuid.UUID) ([]Prescription, int64, error) {
	var list []Prescription
	var total int64
	q := r.db.Model(&Prescription{})
	if patientID != uuid.Nil {
		q = q.Where("patient_id = ?", patientID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Preload("Items").Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repository) FindByID(id uuid.UUID) (*Prescription, error) {
	var p Prescription
	err := r.db.Preload("Items").Where("id = ?", id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

func (r *Repository) Update(p *Prescription) error {
	return r.db.Save(p).Error
}