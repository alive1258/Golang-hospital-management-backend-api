package appointments

import "time"

type CreateRequest struct {
	PatientID       string    `json:"patient_id" validate:"required,uuid"`
	DoctorID        string    `json:"doctor_id" validate:"required,uuid"`
	AppointmentDate time.Time `json:"appointment_date" validate:"required"`
	DurationMinutes int       `json:"duration_minutes" validate:"omitempty,min=5"`
	Reason          string    `json:"reason"`
}

type UpdateRequest struct {
	AppointmentDate *time.Time `json:"appointment_date"`
	DurationMinutes *int       `json:"duration_minutes"`
	Reason          string     `json:"reason"`
	Notes           string     `json:"notes"`
}

type StatusRequest struct {
	Status string `json:"status" validate:"required"`
}

type RescheduleRequest struct {
	NewDate time.Time `json:"new_date" validate:"required"`
}