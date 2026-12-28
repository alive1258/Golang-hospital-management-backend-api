package laboratory

type CreateRequest struct {
	PatientID string `json:"patient_id" validate:"required,uuid"`
	TestName  string `json:"test_name" validate:"required"`
}

type StatusRequest struct {
	Status string `json:"status" validate:"required"`
}

type ResultRequest struct {
	ResultValue    string `json:"result_value" validate:"required"`
	ReferenceRange string `json:"reference_range"`
	ReportURL      string `json:"report_url"`
	Notes          string `json:"notes"`
}