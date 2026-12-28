package patients

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Patient struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	RegistrationNumber string    `gorm:"uniqueIndex;not null" json:"registration_number"`
	FullName           string    `gorm:"not null" json:"full_name"`
	Email              string    `gorm:"index" json:"email"`
	Phone              string    `gorm:"index" json:"phone"`
	DateOfBirth        time.Time `json:"date_of_birth"`
	Gender             string    `json:"gender"`
	BloodGroup         string    `json:"blood_group"`
	Address            string    `json:"address"`
	EmergencyContact   string    `json:"emergency_contact"`
	MedicalHistory     string    `json:"medical_history"`
	IsActive           bool      `gorm:"default:true" json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (p *Patient) BeforeCreate(_ *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}