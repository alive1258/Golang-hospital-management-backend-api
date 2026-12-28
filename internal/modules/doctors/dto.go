package doctors

type CreateRequest struct {
	FullName        string  `json:"full_name" validate:"required"`
	Email           string  `json:"email" validate:"required,email"`
	Phone           string  `json:"phone"`
	Specialization  string  `json:"specialization" validate:"required"`
	DepartmentID    string  `json:"department_id"`
	Qualification   string  `json:"qualification"`
	Experience      int     `json:"experience" validate:"gte=0"`
	LicenseNumber   string  `json:"license_number" validate:"required"`
	ConsultationFee float64 `json:"consultation_fee" validate:"gte=0"`
}

type UpdateRequest struct {
	FullName        string   `json:"full_name"`
	Phone           string   `json:"phone"`
	Specialization  string   `json:"specialization"`
	DepartmentID    string   `json:"department_id"`
	Qualification   string   `json:"qualification"`
	Experience      *int     `json:"experience"`
	ConsultationFee *float64 `json:"consultation_fee"`
	IsAvailable     *bool    `json:"is_available"`
}

type ScheduleRequest struct {
	DayOfWeek   int    `json:"day_of_week" validate:"min=0,max=6"`
	StartTime   string `json:"start_time" validate:"required"`
	EndTime     string `json:"end_time" validate:"required"`
	SlotMinutes int    `json:"slot_minutes" validate:"min=5"`
}