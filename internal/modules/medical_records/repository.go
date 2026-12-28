package medical_records

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(m *MedicalRecord) error {
	return r.db.Create(m).Error
}

func (r *Repository) FindAll(offset, limit int, patientID uuid.UUID) ([]MedicalRecord, int64, error) {
	var list []MedicalRecord
	var total int64
	q := r.db.Model(&MedicalRecord{})
	if patientID != uuid.Nil {
		q = q.Where("patient_id = ?", patientID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("consultation_date desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repository) FindByID(id uuid.UUID) (*MedicalRecord, error) {
	var m MedicalRecord
	err := r.db.Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, err
}

func (r *Repository) Update(m *MedicalRecord) error {
	return r.db.Save(m).Error
}