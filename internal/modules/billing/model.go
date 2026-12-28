package billing

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	PaymentPending        = "pending"
	PaymentPartiallyPaid  = "partially_paid"
	PaymentPaid           = "paid"
	PaymentRefunded       = "refunded"
	PaymentFailed         = "failed"
)

type Invoice struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID     uuid.UUID `gorm:"type:uuid;index;not null" json:"patient_id"`
	InvoiceNumber string    `gorm:"uniqueIndex;not null" json:"invoice_number"`
	Subtotal      float64   `gorm:"not null" json:"subtotal"`
	Tax           float64   `gorm:"not null" json:"tax"`
	Discount      float64   `gorm:"default:0" json:"discount"`
	Total         float64   `gorm:"not null" json:"total"`
	AmountPaid    float64   `gorm:"default:0" json:"amount_paid"`
	PaymentStatus string    `gorm:"default:'pending'" json:"payment_status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Items         []InvoiceItem `gorm:"foreignKey:InvoiceID" json:"items,omitempty"`
}

func (i *Invoice) BeforeCreate(_ *gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}

type InvoiceItem struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	InvoiceID   uuid.UUID `gorm:"type:uuid;index;not null" json:"invoice_id"`
	Description string    `json:"description"`
	Quantity    int       `gorm:"default:1" json:"quantity"`
	UnitPrice   float64   `json:"unit_price"`
	Amount      float64   `json:"amount"`
}

func (it *InvoiceItem) BeforeCreate(_ *gorm.DB) error {
	if it.ID == uuid.Nil {
		it.ID = uuid.New()
	}
	return nil
}

type Payment struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	InvoiceID      uuid.UUID `gorm:"type:uuid;index;not null" json:"invoice_id"`
	PatientID      uuid.UUID `gorm:"type:uuid;index;not null" json:"patient_id"`
	Amount         float64   `json:"amount"`
	Method         string    `json:"method"`
	TransactionRef string    `gorm:"uniqueIndex;not null" json:"transaction_ref"`
	Status         string    `gorm:"default:'success'" json:"status"`
	PaidAt         time.Time `json:"paid_at"`
	CreatedAt      time.Time `json:"created_at"`
}

func (p *Payment) BeforeCreate(_ *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}