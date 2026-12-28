package laboratory

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(t *LabTest) error {
	return r.db.Create(t).Error
}

func (r *Repository) FindAll(offset, limit int, patientID uuid.UUID) ([]LabTest, int64, error) {
	var list []LabTest
	var total int64
	q := r.db.Model(&LabTest{})
	if patientID != uuid.Nil {
		q = q.Where("patient_id = ?", patientID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Preload("Results").Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repository) FindByID(id uuid.UUID) (*LabTest, error) {
	var t LabTest
	err := r.db.Preload("Results").Where("id = ?", id).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &t, err
}

func (r *Repository) Update(t *LabTest) error {
	return r.db.Save(t).Error
}

func (r *Repository) CreateResult(res *LabResult) error {
	return r.db.Create(res).Error
}