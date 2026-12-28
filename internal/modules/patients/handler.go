package patients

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
	g.POST("", h.Create, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleReceptionist))
	g.GET("", h.List, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleReceptionist, middleware.RoleDoctor, middleware.RoleNurse))
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleReceptionist))
	g.DELETE("/:id", h.Delete, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("/search", h.Search)
	g.GET("/:id/appointments", h.Appointments)
	g.GET("/:id/medical-records", h.MedicalRecords)
}

func (h *Handler) Create(c echo.Context) error {
	var req CreateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	p, err := h.svc.Create(req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Patient created", p)
}

func (h *Handler) List(c echo.Context) error {
	params := pagination.FromContext(c)
	search := c.QueryParam("search")
	list, meta, err := h.svc.List(params, search)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Patients retrieved", list, meta)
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
	return response.OK(c, "Patient retrieved", p)
}

func (h *Handler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	var req UpdateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	p, err := h.svc.Update(id, req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Patient updated", p)
}

func (h *Handler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	if err := h.svc.Delete(id); err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Patient deactivated", nil)
}

func (h *Handler) Search(c echo.Context) error {
	params := pagination.FromContext(c)
	search := c.QueryParam("q")
	if search == "" {
		search = c.QueryParam("search")
	}
	list, meta, err := h.svc.List(params, search)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Patients retrieved", list, meta)
}

func (h *Handler) Appointments(c echo.Context) error {
	return response.OK(c, "Patient appointments retrieved", []interface{}{})
}

func (h *Handler) MedicalRecords(c echo.Context) error {
	return response.OK(c, "Patient medical records retrieved", []interface{}{})
}