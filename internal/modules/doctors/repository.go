package doctors

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(d *Doctor) error {
	return r.db.Create(d).Error
}

func (r *Repository) FindAll(offset, limit int, search string) ([]Doctor, int64, error) {
	var list []Doctor
	var total int64
	q := r.db.Model(&Doctor{})
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("full_name ILIKE ? OR email ILIKE ? OR specialization ILIKE ?", like, like, like)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repository) FindByID(id uuid.UUID) (*Doctor, error) {
	var d Doctor
	err := r.db.Where("id = ?", id).First(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &d, err
}

func (r *Repository) Update(d *Doctor) error {
	return r.db.Save(d).Error
}

func (r *Repository) Deactivate(id uuid.UUID) error {
	return r.db.Model(&Doctor{}).Where("id = ?", id).Update("is_active", false).Error
}

func (r *Repository) FindSchedules(doctorID uuid.UUID) ([]DoctorSchedule, error) {
	var list []DoctorSchedule
	err := r.db.Where("doctor_id = ? AND is_active = ?", doctorID, true).Find(&list).Error
	return list, err
}

func (r *Repository) CreateSchedule(s *DoctorSchedule) error {
	return r.db.Create(s).Error
}

func (r *Repository) FindBySpecialization(spec string) ([]Doctor, error) {
	var list []Doctor
	err := r.db.Where("specialization = ? AND is_active = ?", spec, true).Find(&list).Error
	return list, err
}