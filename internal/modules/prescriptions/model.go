package prescriptions

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Medicine struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Name     string    `gorm:"uniqueIndex;not null" json:"name"`
	Category string    `json:"category"`
	Unit     string    `json:"unit"`
}

func (m *Medicine) BeforeCreate(_ *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

type Prescription struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID     uuid.UUID `gorm:"type:uuid;index;not null" json:"patient_id"`
	DoctorID      uuid.UUID `gorm:"type:uuid;index;not null" json:"doctor_id"`
	RecordID      uuid.UUID `gorm:"type:uuid;index" json:"record_id"`
	Notes         string    `json:"notes"`
	IssuedAt      time.Time `json:"issued_at"`
	CreatedAt     time.Time `json:"created_at"`
	Items         []PrescriptionItem `gorm:"foreignKey:PrescriptionID" json:"items,omitempty"`
}

func (p *Prescription) BeforeCreate(_ *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type PrescriptionItem struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PrescriptionID uuid.UUID `gorm:"type:uuid;index;not null" json:"prescription_id"`
	MedicineID     uuid.UUID `gorm:"type:uuid;index;not null" json:"medicine_id"`
	MedicineName   string    `json:"medicine_name"`
	Dosage         string    `json:"dosage"`
	Frequency      string    `json:"frequency"`
	DurationDays   int       `json:"duration_days"`
	Instructions   string    `json:"instructions"`
}

func (i *PrescriptionItem) BeforeCreate(_ *gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}