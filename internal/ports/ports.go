package ports

import "booking-app/internal/domain"

type BookingService interface {
	BookTicket(user domain.UserData) error
	GetFirstNames() []string
	GetRemainingTickets() uint
	ListBookings() []domain.UserData
	FindBookingByEmail(email string) (*domain.UserData, error)
	Health() error
}

type UserRepository interface {
	Save(user domain.UserData) error
	FindAll() []domain.UserData
	FindByEmail(email string) (*domain.UserData, error)
	HealthCheck() error
}

type EmailSender interface {
	SendTicket(user domain.UserData, pdfData []byte, fileName string) error
}

type PDFGenerator interface {
	GenerateTicket(user domain.UserData) ([]byte, error)
}

type ConferenceRepository interface {
	Get() (*domain.Conference, error)
	Remaining() (uint, error)
	ReserveTickets(n uint) error
}
