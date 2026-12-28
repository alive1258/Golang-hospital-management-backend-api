package billing

type InvoiceItemRequest struct {
	Description string  `json:"description" validate:"required"`
	Quantity    int     `json:"quantity" validate:"required,min=1"`
	UnitPrice   float64 `json:"unit_price" validate:"gte=0"`
}

type CreateInvoiceRequest struct {
	PatientID string               `json:"patient_id" validate:"required,uuid"`
	Items     []InvoiceItemRequest `json:"items" validate:"required,min=1,dive"`
	Discount  float64              `json:"discount" validate:"gte=0"`
	Tax       float64              `json:"tax" validate:"gte=0"`
}

type PaymentRequest struct {
	InvoiceID      string  `json:"invoice_id" validate:"required,uuid"`
	Amount         float64 `json:"amount" validate:"required,gt=0"`
	Method         string  `json:"method" validate:"required"`
	TransactionRef string  `json:"transaction_ref" validate:"required"`
}