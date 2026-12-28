package departments

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"hospital-management-api/internal/middleware"
	"hospital-management-api/internal/shared/response"
	"hospital-management-api/internal/shared/validator"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(g *echo.Group, authMW echo.MiddlewareFunc) {
	g.Use(authMW)
	g.POST("", h.Create, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.DELETE("/:id", h.Delete, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("/:id/doctors", h.GetDoctors)
}

func (h *Handler) Create(c echo.Context) error {
	var req CreateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	d, err := h.svc.Create(req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Department created", d)
}

func (h *Handler) List(c echo.Context) error {
	list, err := h.svc.List()
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Departments retrieved", list)
}

func (h *Handler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	d, err := h.svc.Get(id)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Department retrieved", d)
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
	d, err := h.svc.Update(id, req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Department updated", d)
}

func (h *Handler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	if err := h.svc.Delete(id); err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Department deactivated", nil)
}

func (h *Handler) GetDoctors(c echo.Context) error {
	// Placeholder: return empty list; doctors module can populate later.
	return response.OK(c, "Doctors retrieved", []interface{}{})
}