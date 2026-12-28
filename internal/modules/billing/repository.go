package billing

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) DB() *gorm.DB { return r.db }

func (r *Repository) CreateInvoice(inv *Invoice) error {
	return r.db.Create(inv).Error
}

func (r *Repository) FindInvoices(offset, limit int, patientID uuid.UUID) ([]Invoice, int64, error) {
	var list []Invoice
	var total int64
	q := r.db.Model(&Invoice{})
	if patientID != uuid.Nil {
		q = q.Where("patient_id = ?", patientID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Preload("Items").Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repository) FindInvoiceByID(id uuid.UUID) (*Invoice, error) {
	var inv Invoice
	err := r.db.Preload("Items").Where("id = ?", id).First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &inv, err
}

func (r *Repository) UpdateInvoice(inv *Invoice) error {
	return r.db.Save(inv).Error
}

func (r *Repository) CreatePayment(p *Payment) error {
	return r.db.Create(p).Error
}

func (r *Repository) FindPayments(offset, limit int) ([]Payment, int64, error) {
	var list []Payment
	var total int64
	q := r.db.Model(&Payment{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}