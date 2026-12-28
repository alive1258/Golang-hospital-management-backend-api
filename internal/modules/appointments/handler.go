package appointments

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
	g.POST("", h.Create, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleReceptionist, middleware.RolePatient))
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleReceptionist))
	g.PATCH("/:id/status", h.UpdateStatus, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleDoctor, middleware.RoleReceptionist))
	g.POST("/:id/cancel", h.Cancel, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleReceptionist, middleware.RolePatient))
	g.POST("/:id/reschedule", h.Reschedule, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleReceptionist, middleware.RolePatient))
	g.GET("/available-slots", h.AvailableSlots)
}

func (h *Handler) Create(c echo.Context) error {
	var req CreateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	a, err := h.svc.Create(req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Appointment booked", a)
}

func (h *Handler) List(c echo.Context) error {
	params := pagination.FromContext(c)
	filters := map[string]interface{}{}
	if v := c.QueryParam("status"); v != "" {
		filters["status"] = v
	}
	if v := c.QueryParam("doctor_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			filters["doctor_id"] = id
		}
	}
	if v := c.QueryParam("patient_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			filters["patient_id"] = id
		}
	}
	list, meta, err := h.svc.List(params, filters)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Appointments retrieved", list, meta)
}

func (h *Handler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	a, err := h.svc.Get(id)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Appointment retrieved", a)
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
	a, err := h.svc.Update(id, req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Appointment updated", a)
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
	a, err := h.svc.UpdateStatus(id, req.Status)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Appointment status updated", a)
}

func (h *Handler) Cancel(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	a, err := h.svc.Cancel(id)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Appointment cancelled", a)
}

func (h *Handler) Reschedule(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	var req RescheduleRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	a, err := h.svc.Reschedule(id, req.NewDate)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Appointment rescheduled", a)
}

func (h *Handler) AvailableSlots(c echo.Context) error {
	// Simplified: return sample slots. Production should generate from doctor schedules.
	slots := []string{"09:00", "09:30", "10:00", "10:30", "11:00"}
	return response.OK(c, "Available slots retrieved", slots)
}