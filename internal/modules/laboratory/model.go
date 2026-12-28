package laboratory

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	StatusRequested = "requested"
	StatusInProgress = "in_progress"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
)

type LabTest struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID  uuid.UUID `gorm:"type:uuid;index;not null" json:"patient_id"`
	DoctorID   uuid.UUID `gorm:"type:uuid;index;not null" json:"doctor_id"`
	TechnicianID uuid.UUID `gorm:"type:uuid;index" json:"technician_id"`
	TestName   string    `gorm:"not null" json:"test_name"`
	Status     string    `gorm:"default:'requested'" json:"status"`
	RequestedAt time.Time `json:"requested_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Results    []LabResult `gorm:"foreignKey:LabTestID" json:"results,omitempty"`
}

func (t *LabTest) BeforeCreate(_ *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

type LabResult struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	LabTestID   uuid.UUID `gorm:"type:uuid;index;not null" json:"lab_test_id"`
	ResultValue string    `json:"result_value"`
	ReferenceRange string `json:"reference_range"`
	ReportURL   string    `json:"report_url"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
}

func (r *LabResult) BeforeCreate(_ *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}