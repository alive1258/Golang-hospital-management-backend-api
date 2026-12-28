package billing

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "hospital-management-api/internal/shared/errors"
	"hospital-management-api/internal/shared/pagination"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateInvoice(req CreateInvoiceRequest) (*Invoice, error) {
	patientID, err := uuid.Parse(req.PatientID)
	if err != nil {
		return nil, apperrors.New("VALIDATION_ERROR", "Invalid patient id", 422)
	}
	inv := &Invoice{
		PatientID:     patientID,
		InvoiceNumber: fmt.Sprintf("INV-%d-%s", time.Now().Year(), uuid.NewString()[:8]),
		Discount:      req.Discount,
		Tax:           req.Tax,
		PaymentStatus: PaymentPending,
	}
	var subtotal float64
	for _, it := range req.Items {
		amount := float64(it.Quantity) * it.UnitPrice
		subtotal += amount
		inv.Items = append(inv.Items, InvoiceItem{
			Description: it.Description,
			Quantity:    it.Quantity,
			UnitPrice:   it.UnitPrice,
			Amount:      amount,
		})
	}
	if subtotal < 0 {
		return nil, apperrors.New("VALIDATION_ERROR", "Subtotal cannot be negative", 422)
	}
	inv.Subtotal = subtotal
	inv.Total = subtotal + req.Tax - req.Discount
	if inv.Total < 0 {
		inv.Total = 0
	}
	if err := s.repo.CreateInvoice(inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func (s *Service) ListInvoices(params pagination.Params, patientID uuid.UUID) ([]Invoice, pagination.Meta, error) {
	list, total, err := s.repo.FindInvoices(params.Offset(), params.Limit, patientID)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return list, pagination.BuildMeta(params, total), nil
}

func (s *Service) GetInvoice(id uuid.UUID) (*Invoice, error) {
	inv, err := s.repo.FindInvoiceByID(id)
	if err != nil {
		return nil, err
	}
	if inv == nil {
		return nil, apperrors.ErrNotFound
	}
	return inv, nil
}

func (s *Service) CreatePayment(req PaymentRequest) (*Payment, error) {
	invoiceID, err := uuid.Parse(req.InvoiceID)
	if err != nil {
		return nil, apperrors.New("VALIDATION_ERROR", "Invalid invoice id", 422)
	}

	var payment *Payment
	err = s.repo.DB().Transaction(func(tx *gorm.DB) error {
		var inv Invoice
		if err := tx.Preload("Items").Where("id = ?", invoiceID).First(&inv).Error; err != nil {
			return err
		}
		if req.Amount > inv.Total-inv.AmountPaid+0.001 {
			return apperrors.New("OVERPAYMENT", "Payment exceeds outstanding balance", 400)
		}

		p := &Payment{
			InvoiceID:      inv.ID,
			PatientID:      inv.PatientID,
			Amount:         req.Amount,
			Method:         req.Method,
			TransactionRef: req.TransactionRef,
			Status:         "success",
			PaidAt:         time.Now().UTC(),
		}
		if err := tx.Create(p).Error; err != nil {
			return err
		}
		payment = p

		inv.AmountPaid += req.Amount
		if inv.AmountPaid >= inv.Total-0.001 {
			inv.PaymentStatus = PaymentPaid
		} else {
			inv.PaymentStatus = PaymentPartiallyPaid
		}
		return tx.Save(&inv).Error
	})
	if err != nil {
		return nil, err
	}
	return payment, nil
}

func (s *Service) ListPayments(params pagination.Params) ([]Payment, pagination.Meta, error) {
	list, total, err := s.repo.FindPayments(params.Offset(), params.Limit)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return list, pagination.BuildMeta(params, total), nil
}