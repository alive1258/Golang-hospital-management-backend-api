package patients

import "time"

type CreateRequest struct {
	FullName         string    `json:"full_name" validate:"required"`
	Email            string    `json:"email" validate:"omitempty,email"`
	Phone            string    `json:"phone" validate:"required"`
	DateOfBirth      time.Time `json:"date_of_birth"`
	Gender           string    `json:"gender"`
	BloodGroup       string    `json:"blood_group"`
	Address          string    `json:"address"`
	EmergencyContact string    `json:"emergency_contact"`
	MedicalHistory   string    `json:"medical_history"`
}

type UpdateRequest struct {
	FullName         string `json:"full_name"`
	Email            string `json:"email" validate:"omitempty,email"`
	Phone            string `json:"phone"`
	BloodGroup       string `json:"blood_group"`
	Address          string `json:"address"`
	EmergencyContact string `json:"emergency_contact"`
	MedicalHistory   string `json:"medical_history"`
}