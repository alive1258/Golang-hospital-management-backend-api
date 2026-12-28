package medical_records

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MedicalRecord struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID       uuid.UUID `gorm:"type:uuid;index;not null" json:"patient_id"`
	DoctorID        uuid.UUID `gorm:"type:uuid;index;not null" json:"doctor_id"`
	AppointmentID   uuid.UUID `gorm:"type:uuid;index" json:"appointment_id"`
	ConsultationDate time.Time `json:"consultation_date"`
	ChiefComplaint  string    `json:"chief_complaint"`
	Diagnosis       string    `json:"diagnosis"`
	TreatmentPlan   string    `json:"treatment_plan"`
	Notes           string    `json:"notes"`
	FollowUpDate    *time.Time `json:"follow_up_date,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (m *MedicalRecord) BeforeCreate(_ *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

type VitalSign struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID   uuid.UUID `gorm:"type:uuid;index;not null" json:"patient_id"`
	RecordedBy  uuid.UUID `gorm:"type:uuid" json:"recorded_by"`
	Temperature float64   `json:"temperature"`
	BloodPressure string  `json:"blood_pressure"`
	HeartRate   int       `json:"heart_rate"`
	RespiratoryRate int   `json:"respiratory_rate"`
	OxygenSaturation float64 `json:"oxygen_saturation"`
	Weight      float64   `json:"weight"`
	Height      float64   `json:"height"`
	RecordedAt  time.Time `json:"recorded_at"`
}

func (v *VitalSign) BeforeCreate(_ *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

type Diagnosis struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	RecordID  uuid.UUID `gorm:"type:uuid;index;not null" json:"record_id"`
	Code      string    `json:"code"`
	Description string  `json:"description"`
	Severity  string    `json:"severity"`
}

func (d *Diagnosis) BeforeCreate(_ *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}