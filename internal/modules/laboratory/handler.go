package laboratory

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
	g.GET("", h.List, middleware.RequireAnyRole(middleware.RoleDoctor, middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleLabTech, middleware.RoleNurse))
	g.GET("/:id", h.Get)
	g.PATCH("/:id/status", h.UpdateStatus, middleware.RequireAnyRole(middleware.RoleLabTech, middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.POST("/:id/results", h.AddResult, middleware.RequireAnyRole(middleware.RoleLabTech, middleware.RoleAdmin, middleware.RoleSuperAdmin))
}

func (h *Handler) Create(c echo.Context) error {
	var req CreateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	doctorID, _ := uuid.Parse(middleware.GetUserID(c))
	t, err := h.svc.Create(doctorID, req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Lab test requested", t)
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
	return response.OKPaginated(c, "Lab tests retrieved", list, meta)
}

func (h *Handler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	t, err := h.svc.Get(id)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Lab test retrieved", t)
}

func (h *Handler) UpdateStatus(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	var req StatusRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	t, err := h.svc.UpdateStatus(id, req.Status)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Lab test status updated", t)
}

func (h *Handler) AddResult(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	var req ResultRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	res, err := h.svc.AddResult(id, req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Lab result added", res)
}