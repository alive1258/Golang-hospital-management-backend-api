package appointments

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) DB() *gorm.DB { return r.db }

func (r *Repository) Create(a *Appointment) error {
	return r.db.Create(a).Error
}

func (r *Repository) FindAll(offset, limit int, filters map[string]interface{}) ([]Appointment, int64, error) {
	var list []Appointment
	var total int64
	q := r.db.Model(&Appointment{})
	for k, v := range filters {
		q = q.Where(k+" = ?", v)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("appointment_date asc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repository) FindByID(id uuid.UUID) (*Appointment, error) {
	var a Appointment
	err := r.db.Where("id = ?", id).First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &a, err
}

func (r *Repository) Update(a *Appointment) error {
	return r.db.Save(a).Error
}

// HasDoctorConflict checks for overlapping non-cancelled appointments.
func (r *Repository) HasDoctorConflict(tx *gorm.DB, doctorID uuid.UUID, start time.Time, durationMinutes int, excludeID uuid.UUID) (bool, error) {
	end := start.Add(time.Duration(durationMinutes) * time.Minute)
	var count int64
	q := tx.Model(&Appointment{}).
		Where("doctor_id = ? AND status NOT IN ?", doctorID, []string{StatusCancelled, StatusNoShow}).
		Where("appointment_date < ? AND appointment_date + (duration_minutes || ' minutes')::interval > ?", end, start)
	if excludeID != uuid.Nil {
		q = q.Where("id <> ?", excludeID)
	}
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repository) HasPatientConflict(tx *gorm.DB, patientID uuid.UUID, start time.Time, durationMinutes int, excludeID uuid.UUID) (bool, error) {
	end := start.Add(time.Duration(durationMinutes) * time.Minute)
	var count int64
	q := tx.Model(&Appointment{}).
		Where("patient_id = ? AND status NOT IN ?", patientID, []string{StatusCancelled, StatusNoShow}).
		Where("appointment_date < ? AND appointment_date + (duration_minutes || ' minutes')::interval > ?", end, start)
	if excludeID != uuid.Nil {
		q = q.Where("id <> ?", excludeID)
	}
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}