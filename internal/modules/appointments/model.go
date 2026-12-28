package appointments

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	StatusPending    = "pending"
	StatusConfirmed  = "confirmed"
	StatusCheckedIn  = "checked_in"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
	StatusCancelled  = "cancelled"
	StatusNoShow     = "no_show"
)

type Appointment struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID       uuid.UUID `gorm:"type:uuid;index;not null" json:"patient_id"`
	DoctorID        uuid.UUID `gorm:"type:uuid;index;not null" json:"doctor_id"`
	AppointmentDate time.Time `gorm:"index;not null" json:"appointment_date"`
	DurationMinutes int       `gorm:"default:30" json:"duration_minutes"`
	Status          string    `gorm:"index;not null;default:'pending'" json:"status"`
	Reason          string    `json:"reason"`
	Notes           string    `json:"notes"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (a *Appointment) BeforeCreate(_ *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}