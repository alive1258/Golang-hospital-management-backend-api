package departments

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(d *Department) error {
	return r.db.Create(d).Error
}

func (r *Repository) FindAll() ([]Department, error) {
	var list []Department
	err := r.db.Order("name asc").Find(&list).Error
	return list, err
}

func (r *Repository) FindByID(id uuid.UUID) (*Department, error) {
	var d Department
	err := r.db.Where("id = ?", id).First(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &d, err
}

func (r *Repository) Update(d *Department) error {
	return r.db.Save(d).Error
}

func (r *Repository) Delete(id uuid.UUID) error {
	return r.db.Model(&Department{}).Where("id = ?", id).Update("is_active", false).Error
}

func (r *Repository) FindDoctorsByDepartment(id uuid.UUID) (interface{}, error) {
	return nil, nil
}