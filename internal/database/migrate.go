package database

import (
	"gorm.io/gorm"

	"hospital-management-api/internal/modules/appointments"
	"hospital-management-api/internal/modules/auth"
	"hospital-management-api/internal/modules/billing"
	"hospital-management-api/internal/modules/departments"
	"hospital-management-api/internal/modules/doctors"
	"hospital-management-api/internal/modules/laboratory"
	"hospital-management-api/internal/modules/medical_records"
	"hospital-management-api/internal/modules/patients"
	"hospital-management-api/internal/modules/prescriptions"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&auth.Role{},
		&auth.Permission{},
		&auth.RolePermission{},
		&auth.User{},
		&auth.RefreshToken{},

		&departments.Department{},
		&patients.Patient{},
		&doctors.Doctor{},
		&doctors.DoctorSchedule{},

		&appointments.Appointment{},
		&medical_records.MedicalRecord{},
		&medical_records.VitalSign{},
		&medical_records.Diagnosis{},

		&prescriptions.Medicine{},
		&prescriptions.Prescription{},
		&prescriptions.PrescriptionItem{},

		&laboratory.LabTest{},
		&laboratory.LabResult{},

		&billing.Invoice{},
		&billing.InvoiceItem{},
		&billing.Payment{},
	)
}