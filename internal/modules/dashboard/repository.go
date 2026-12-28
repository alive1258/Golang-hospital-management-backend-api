package dashboard

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) CountTable(table string) (int64, error) {
	var count int64
	err := r.db.Table(table).Count(&count).Error
	return count, err
}

func (r *Repository) TodayAppointments() (int64, error) {
	var count int64
	err := r.db.Table("appointments").
		Where("DATE(appointment_date) = CURRENT_DATE").
		Count(&count).Error
	return count, err
}

func (r *Repository) AppointmentsByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Table("appointments").Where("status = ?", status).Count(&count).Error
	return count, err
}

func (r *Repository) TotalRevenue() (float64, error) {
	var total float64
	err := r.db.Table("payments").Select("COALESCE(SUM(amount),0)").Scan(&total).Error
	return total, err
}