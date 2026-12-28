package doctors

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
	g.POST("", h.Create, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("", h.List)
	g.GET("/specializations", h.Specializations)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.DELETE("/:id", h.Delete, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("/:id/schedule", h.Schedule)
	g.POST("/:id/schedule", h.AddSchedule, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin))
	g.GET("/:id/appointments", h.Appointments)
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
	return response.Created(c, "Doctor created", d)
}

func (h *Handler) List(c echo.Context) error {
	params := pagination.FromContext(c)
	search := c.QueryParam("search")
	list, meta, err := h.svc.List(params, search)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Doctors retrieved", list, meta)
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
	return response.OK(c, "Doctor retrieved", d)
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
	return response.OK(c, "Doctor updated", d)
}

func (h *Handler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	if err := h.svc.Delete(id); err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Doctor deactivated", nil)
}

func (h *Handler) Schedule(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	scheds, err := h.svc.Schedules(id)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Doctor schedule retrieved", scheds)
}

func (h *Handler) AddSchedule(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	var req ScheduleRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	sched, err := h.svc.AddSchedule(id, req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Schedule added", sched)
}

func (h *Handler) Specializations(c echo.Context) error {
	specs := []string{
		"Cardiology", "Neurology", "Orthopedics", "Dermatology",
		"Pediatrics", "Gynecology", "General Medicine", "Emergency Medicine",
	}
	return response.OK(c, "Specializations retrieved", specs)
}

func (h *Handler) Appointments(c echo.Context) error {
	return response.OK(c, "Doctor appointments retrieved", []interface{}{})
}