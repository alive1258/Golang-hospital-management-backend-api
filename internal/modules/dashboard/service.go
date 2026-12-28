package dashboard

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

type Overview struct {
	TotalPatients         int64   `json:"total_patients"`
	TotalDoctors          int64   `json:"total_doctors"`
	TotalAppointments     int64   `json:"total_appointments"`
	TodayAppointments     int64   `json:"today_appointments"`
	CompletedAppointments int64   `json:"completed_appointments"`
	CancelledAppointments int64   `json:"cancelled_appointments"`
	TotalRevenue          float64 `json:"total_revenue"`
}

func (s *Service) Overview() (*Overview, error) {
	patients, _ := s.repo.CountTable("patients")
	doctors, _ := s.repo.CountTable("doctors")
	appts, _ := s.repo.CountTable("appointments")
	today, _ := s.repo.TodayAppointments()
	completed, _ := s.repo.AppointmentsByStatus("completed")
	cancelled, _ := s.repo.AppointmentsByStatus("cancelled")
	revenue, _ := s.repo.TotalRevenue()

	return &Overview{
		TotalPatients:         patients,
		TotalDoctors:          doctors,
		TotalAppointments:     appts,
		TodayAppointments:     today,
		CompletedAppointments: completed,
		CancelledAppointments: cancelled,
		TotalRevenue:          revenue,
	}, nil
}