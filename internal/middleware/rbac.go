package middleware

import (
	"github.com/labstack/echo/v4"

	apperrors "hospital-management-api/internal/shared/errors"
)

// Role constants
const (
	RoleSuperAdmin   = "super_admin"
	RoleAdmin        = "admin"
	RoleDoctor       = "doctor"
	RoleReceptionist = "receptionist"
	RoleNurse        = "nurse"
	RoleLabTech      = "lab_technician"
	RolePharmacist   = "pharmacist"
	RoleAccountant   = "accountant"
	RolePatient      = "patient"
)

// RequireAnyRole is an alias kept for clarity.
func RequireAnyRole(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role := GetRole(c)
			for _, r := range roles {
				if role == r {
					return next(c)
				}
			}
			return apperrors.ErrForbidden
		}
	}
}