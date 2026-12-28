package doctors

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Doctor struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	FullName       string    `gorm:"not null" json:"full_name"`
	Email          string    `gorm:"uniqueIndex;not null" json:"email"`
	Phone          string    `json:"phone"`
	Specialization string    `gorm:"index" json:"specialization"`
	DepartmentID   uuid.UUID `gorm:"type:uuid;index" json:"department_id"`
	Qualification  string    `json:"qualification"`
	Experience     int       `json:"experience"`
	LicenseNumber  string    `gorm:"uniqueIndex;not null" json:"license_number"`
	ConsultationFee float64  `json:"consultation_fee"`
	IsAvailable    bool      `gorm:"default:true" json:"is_available"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (d *Doctor) BeforeCreate(_ *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}

type DoctorSchedule struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	DoctorID  uuid.UUID `gorm:"type:uuid;index;not null" json:"doctor_id"`
	DayOfWeek int       `gorm:"not null" json:"day_of_week"` // 0=Sunday..6=Saturday
	StartTime string    `gorm:"not null" json:"start_time"`  // "09:00"
	EndTime   string    `gorm:"not null" json:"end_time"`    // "17:00"
	SlotMinutes int     `gorm:"default:30" json:"slot_minutes"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *DoctorSchedule) BeforeCreate(_ *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}