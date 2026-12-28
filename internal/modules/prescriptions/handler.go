package prescriptions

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
	g.POST("", h.Create, middleware.RequireAnyRole(middleware.RoleDoctor, middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update, middleware.RequireAnyRole(middleware.RoleDoctor, middleware.RoleAdmin, middleware.RoleSuperAdmin))
}

func (h *Handler) Create(c echo.Context) error {
	var req CreateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	doctorID, _ := uuid.Parse(middleware.GetUserID(c))
	p, err := h.svc.Create(doctorID, req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Prescription created", p)
}

func (h *Handler) List(c echo.Context) error {
	params := pagination.FromContext(c)
	var patientID uuid.UUID
	if v := c.QueryParam("patient_id"); v != "" {
		patientID, _ = uuid.Parse(v)
	}
	list, meta, err := h.svc.List(params, patientID)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Prescriptions retrieved", list, meta)
}

func (h *Handler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	p, err := h.svc.Get(id)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Prescription retrieved", p)
}

func (h *Handler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	var body struct {
		Notes string `json:"notes"`
	}
	if err := c.Bind(&body); err != nil {
		return response.Error(c, err)
	}
	p, err := h.svc.Update(id, body.Notes)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Prescription updated", p)
}