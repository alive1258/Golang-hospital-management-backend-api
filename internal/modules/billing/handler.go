package billing

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"hospital-management-api/internal/middleware"
	"hospital-management-api/internal/shared/pagination"
	"hospital-management-api/internal/shared/response"
	"hospital-management-api/internal/shared/validator"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(g *echo.Group, authMW echo.MiddlewareFunc) {
	g.Use(authMW)
	g.POST("/invoices", h.CreateInvoice, middleware.RequireAnyRole(middleware.RoleAccountant, middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("/invoices", h.ListInvoices, middleware.RequireAnyRole(middleware.RoleAccountant, middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("/invoices/:id", h.GetInvoice, middleware.RequireAnyRole(middleware.RoleAccountant, middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.POST("/payments", h.CreatePayment, middleware.RequireAnyRole(middleware.RoleAccountant, middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("/payments", h.ListPayments, middleware.RequireAnyRole(middleware.RoleAccountant, middleware.RoleAdmin, middleware.RoleSuperAdmin))
}

func (h *Handler) CreateInvoice(c echo.Context) error {
	var req CreateInvoiceRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	inv, err := h.svc.CreateInvoice(req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Invoice created", inv)
}

func (h *Handler) ListInvoices(c echo.Context) error {
	params := pagination.FromContext(c)
	var patientID uuid.UUID
	if v := c.QueryParam("patient_id"); v != "" {
		patientID, _ = uuid.Parse(v)
	}
	list, meta, err := h.svc.ListInvoices(params, patientID)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Invoices retrieved", list, meta)
}

func (h *Handler) GetInvoice(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	inv, err := h.svc.GetInvoice(id)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Invoice retrieved", inv)
}

func (h *Handler) CreatePayment(c echo.Context) error {
	var req PaymentRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	p, err := h.svc.CreatePayment(req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Payment recorded", p)
}

func (h *Handler) ListPayments(c echo.Context) error {
	params := pagination.FromContext(c)
	list, meta, err := h.svc.ListPayments(params)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Payments retrieved", list, meta)
}