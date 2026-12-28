package medical_records

import "time"

type CreateRequest struct {
	PatientID        string     `json:"patient_id" validate:"required,uuid"`
	AppointmentID    string     `json:"appointment_id"`
	ConsultationDate time.Time  `json:"consultation_date"`
	ChiefComplaint   string     `json:"chief_complaint"`
	Diagnosis        string     `json:"diagnosis" validate:"required"`
	TreatmentPlan    string     `json:"treatment_plan"`
	Notes            string     `json:"notes"`
	FollowUpDate     *time.Time `json:"follow_up_date,omitempty"`
}

type UpdateRequest struct {
	ChiefComplaint string     `json:"chief_complaint"`
	Diagnosis      string     `json:"diagnosis"`
	TreatmentPlan  string     `json:"treatment_plan"`
	Notes          string     `json:"notes"`
	FollowUpDate   *time.Time `json:"follow_up_date,omitempty"`
}