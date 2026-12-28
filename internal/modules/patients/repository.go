package patients

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(p *Patient) error {
	return r.db.Create(p).Error
}

func (r *Repository) FindAll(offset, limit int, search string) ([]Patient, int64, error) {
	var list []Patient
	var total int64
	q := r.db.Model(&Patient{})
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("full_name ILIKE ? OR email ILIKE ? OR phone ILIKE ? OR registration_number ILIKE ?", like, like, like, like)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repository) FindByID(id uuid.UUID) (*Patient, error) {
	var p Patient
	err := r.db.Where("id = ?", id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

func (r *Repository) Update(p *Patient) error {
	return r.db.Save(p).Error
}

func (r *Repository) Deactivate(id uuid.UUID) error {
	return r.db.Model(&Patient{}).Where("id = ?", id).Update("is_active", false).Error
}