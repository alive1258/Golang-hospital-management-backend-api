package app

import (
	"log/slog"

	"github.com/labstack/echo/v4"
	echoMW "github.com/labstack/echo/v4/middleware"
	"gorm.io/gorm"

	"hospital-management-api/config"
	"hospital-management-api/internal/middleware"
	"hospital-management-api/internal/modules/appointments"
	"hospital-management-api/internal/modules/auth"
	"hospital-management-api/internal/modules/billing"
	"hospital-management-api/internal/modules/dashboard"
	"hospital-management-api/internal/modules/departments"
	"hospital-management-api/internal/modules/doctors"
	"hospital-management-api/internal/modules/laboratory"
	"hospital-management-api/internal/modules/medical_records"
	"hospital-management-api/internal/modules/patients"
	"hospital-management-api/internal/modules/prescriptions"
	apperrors "hospital-management-api/internal/shared/errors"
	"hospital-management-api/internal/shared/response"
	"hospital-management-api/internal/shared/validator"
)

type App struct {
	Echo *echo.Echo
	DB   *gorm.DB
	Cfg  *config.Config
	Log  *slog.Logger
}

func New(cfg *config.Config, db *gorm.DB, log *slog.Logger) *App {
	e := echo.New()
	e.Validator = validator.New()

	e.Use(echoMW.Recover())
	e.Use(echoMW.CORS())
	e.Use(middleware.RequestLogger(log))

	e.HTTPErrorHandler = func(err error, c echo.Context) {
		_ = response.Error(c, err)
	}

	authMW := middleware.NewAuthMiddleware(cfg.JWTSecret).Authenticate

	v1 := e.Group("/api/v1")

	// Auth
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, cfg)
	authHandler := auth.NewHandler(authSvc)
	authGroup := v1.Group("/auth")
	authHandler.RegisterRoutes(authGroup, authMW)

	// Departments
	deptRepo := departments.NewRepository(db)
	deptSvc := departments.NewService(deptRepo)
	deptHandler := departments.NewHandler(deptSvc)
	deptHandler.RegisterRoutes(v1.Group("/departments"), authMW)

	// Patients
	patientRepo := patients.NewRepository(db)
	patientSvc := patients.NewService(patientRepo)
	patientHandler := patients.NewHandler(patientSvc)
	patientHandler.RegisterRoutes(v1.Group("/patients"), authMW)

	// Doctors
	doctorRepo := doctors.NewRepository(db)
	doctorSvc := doctors.NewService(doctorRepo)
	doctorHandler := doctors.NewHandler(doctorSvc)
	doctorHandler.RegisterRoutes(v1.Group("/doctors"), authMW)

	// Appointments
	apptRepo := appointments.NewRepository(db)
	apptSvc := appointments.NewService(apptRepo)
	apptHandler := appointments.NewHandler(apptSvc)
	apptHandler.RegisterRoutes(v1.Group("/appointments"), authMW)

	// Medical Records
	mrRepo := medical_records.NewRepository(db)
	mrSvc := medical_records.NewService(mrRepo)
	mrHandler := medical_records.NewHandler(mrSvc)
	mrHandler.RegisterRoutes(v1.Group("/medical-records"), authMW)

	// Prescriptions
	prescRepo := prescriptions.NewRepository(db)
	prescSvc := prescriptions.NewService(prescRepo)
	prescHandler := prescriptions.NewHandler(prescSvc)
	prescHandler.RegisterRoutes(v1.Group("/prescriptions"), authMW)

	// Laboratory
	labRepo := laboratory.NewRepository(db)
	labSvc := laboratory.NewService(labRepo)
	labHandler := laboratory.NewHandler(labSvc)
	labHandler.RegisterRoutes(v1.Group("/lab-tests"), authMW)

	// Billing
	billRepo := billing.NewRepository(db)
	billSvc := billing.NewService(billRepo)
	billHandler := billing.NewHandler(billSvc)
	billHandler.RegisterRoutes(v1.Group(""), authMW)

	// Dashboard
	dashRepo := dashboard.NewRepository(db)
	dashSvc := dashboard.NewService(dashRepo)
	dashHandler := dashboard.NewHandler(dashSvc)
	dashHandler.RegisterRoutes(v1.Group("/dashboard"), authMW)

	// Health
	e.GET("/health", func(c echo.Context) error {
		return response.OK(c, "OK", map[string]string{"status": "healthy"})
	})

	_ = apperrors.ErrInternal // keep import used

	return &App{Echo: e, DB: db, Cfg: cfg, Log: log}
}