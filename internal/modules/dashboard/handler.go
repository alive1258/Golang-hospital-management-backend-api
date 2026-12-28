package dashboard

import (
	"github.com/labstack/echo/v4"

	"hospital-management-api/internal/middleware"
	"hospital-management-api/internal/shared/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(g *echo.Group, authMW echo.MiddlewareFunc) {
	g.Use(authMW)
	g.GET("/overview", h.Overview, middleware.RequireAnyRole(middleware.RoleAdmin, middleware.RoleSuperAdmin, middleware.RoleAccountant))
	g.GET("/appointments", h.Appointments)
	g.GET("/revenue", h.Revenue)
	g.GET("/patients", h.Patients)
	g.GET("/doctors", h.Doctors)
}

func (h *Handler) Overview(c echo.Context) error {
	o, err := h.svc.Overview()
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Dashboard overview retrieved", o)
}

func (h *Handler) Appointments(c echo.Context) error {
	o, _ := h.svc.Overview()
	return response.OK(c, "Appointment stats retrieved", map[string]interface{}{
		"total":     o.TotalAppointments,
		"today":     o.TodayAppointments,
		"completed": o.CompletedAppointments,
		"cancelled": o.CancelledAppointments,
	})
}

func (h *Handler) Revenue(c echo.Context) error {
	o, _ := h.svc.Overview()
	return response.OK(c, "Revenue stats retrieved", map[string]interface{}{
		"total_revenue": o.TotalRevenue,
	})
}

func (h *Handler) Patients(c echo.Context) error {
	o, _ := h.svc.Overview()
	return response.OK(c, "Patient stats retrieved", map[string]interface{}{
		"total_patients": o.TotalPatients,
	})
}

func (h *Handler) Doctors(c echo.Context) error {
	o, _ := h.svc.Overview()
	return response.OK(c, "Doctor stats retrieved", map[string]interface{}{
		"total_doctors": o.TotalDoctors,
	})
}