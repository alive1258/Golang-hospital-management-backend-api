package prescriptions

type ItemRequest struct {
	MedicineID   string `json:"medicine_id"`
	MedicineName string `json:"medicine_name" validate:"required"`
	Dosage       string `json:"dosage" validate:"required"`
	Frequency    string `json:"frequency" validate:"required"`
	DurationDays int    `json:"duration_days" validate:"gte=1"`
	Instructions string `json:"instructions"`
}

type CreateRequest struct {
	PatientID string        `json:"patient_id" validate:"required,uuid"`
	RecordID  string        `json:"record_id"`
	Notes     string        `json:"notes"`
	Items     []ItemRequest `json:"items" validate:"required,min=1,dive"`
}