package application

import (
	"booking-app/internal/domain"
	"booking-app/internal/ports"
	"fmt"
)

type BookingServiceImpl struct {
	repo     ports.UserRepository
	confRepo ports.ConferenceRepository
	email    ports.EmailSender
	pdfGen   ports.PDFGenerator
}

func NewBookingService(
	repo ports.UserRepository,
	confRepo ports.ConferenceRepository,
	email ports.EmailSender,
	pdfGen ports.PDFGenerator,
) *BookingServiceImpl {
	return &BookingServiceImpl{
		repo:     repo,
		confRepo: confRepo,
		email:    email,
		pdfGen:   pdfGen,
	}
}

func (b *BookingServiceImpl) BookTicket(user domain.UserData) error {
	if user.NumberOfTickets == 0 {
		return domain.ErrInvalidTicketNum
	}

	if err := b.confRepo.ReserveTickets(user.NumberOfTickets); err != nil {
		return err
	}

	if err := b.repo.Save(user); err != nil {
		return err
	}

	pdfData, err := b.pdfGen.GenerateTicket(user)
	if err != nil {
		return err
	}

	fileName := fmt.Sprintf("%s_%s_ticket.pdf", user.FirstName, user.LastName)
	if err := b.email.SendTicket(user, pdfData, fileName); err != nil {
		return err
	}

	return nil
}

func (b *BookingServiceImpl) GetFirstNames() []string {
	users := b.repo.FindAll()
	firstNames := make([]string, 0, len(users))
	for _, u := range users {
		firstNames = append(firstNames, u.FirstName)
	}
	return firstNames
}

func (b *BookingServiceImpl) GetRemainingTickets() uint {
	n, err := b.confRepo.Remaining()
	if err != nil {
		return 0
	}
	return n
}

func (b *BookingServiceImpl) ListBookings() []domain.UserData {
	return b.repo.FindAll()
}

func (b *BookingServiceImpl) FindBookingByEmail(email string) (*domain.UserData, error) {
	u, err := b.repo.FindByEmail(email)
	if err != nil {
		return nil, domain.ErrBookingNotFound
	}
	return u, nil
}

func (b *BookingServiceImpl) Health() error {
	return b.repo.HealthCheck()
}
