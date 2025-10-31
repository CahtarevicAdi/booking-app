package application

import (
	"booking-app/internal/domain"
	"booking-app/internal/ports"
	"testing"
)

type fakeRepo struct {
	users     []domain.UserData
	saveErr   error
	findErr   error
	healthErr error
}

func (f *fakeRepo) Save(u domain.UserData) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.users = append(f.users, u)
	return nil
}

func (f *fakeRepo) FindAll() []domain.UserData { return append([]domain.UserData(nil), f.users...) }
func (f *fakeRepo) FindByEmail(email string) (*domain.UserData, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	for i := range f.users {
		if f.users[i].Email == email {
			return &f.users[i], nil
		}
	}
	return nil, domain.ErrBookingNotFound
}

func (f *fakeRepo) HealthCheck() error { return f.healthErr }

type fakeEmail struct{ called bool }

func (f *fakeEmail) SendTicket(_ domain.UserData, _ []byte, _ string) error {
	f.called = true
	return nil
}

type fakePDF struct {
	payload []byte
	err     error
}

func (f *fakePDF) GenerateTicket(_ domain.UserData) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	return []byte("pdf"), nil
}

func newService(conf domain.Conference, r ports.UserRepository) *BookingServiceImpl {
	return NewBookingService(r, &fakeEmail{}, &fakePDF{}, conf)
}

func TestBookTicket_SucceedsAndDecramentsRemaining(t *testing.T) {
	conf := domain.Conference{Name: "X", TotalTickets: 10, RemainingTickets: 10}
	repo := &fakeRepo{}
	email := &fakeEmail{}
	pdf := &fakePDF{}
	svc := NewBookingService(repo, email, pdf, conf)

	u := domain.UserData{FirstName: "Adi", LastName: "C", Email: "a@a.com", NumberOfTickets: 2}
	if err := svc.BookTicket(u); err != nil {
		t.Fatalf("BookTicket returned error: %v", err)
	}

	if got := svc.GetRemainingTickets(); got != 8 {
		t.Fatalf("remaining tickets = %d, want 8", got)
	}
	if len(repo.users) != 1 {
		t.Fatalf("repo users = %d, want 1", len(repo.users))
	}
	if !email.called {
		t.Fatalf("expected email to be sent")
	}
}

func TestBookTicket_InvalidTickets(t *testing.T) {
	conf := domain.Conference{Name: "X", TotalTickets: 5, RemainingTickets: 5}
	svc := newService(conf, &fakeRepo{})

	u := domain.UserData{FirstName: "Bad", Email: "b@b.com", NumberOfTickets: 0}
	err := svc.BookTicket(u)
	if err == nil || err != domain.ErrInvalidTicketNum {
		t.Fatalf("expected ErrInvalidTicketNum, got %v", err)
	}
}

func TestFindBookingByEmail_NotFound(t *testing.T) {
	conf := domain.Conference{Name: "X", TotalTickets: 5, RemainingTickets: 5}
	repo := &fakeRepo{}
	svc := newService(conf, repo)

	_, err := svc.FindBookingByEmail("no@no.com")
	if err == nil || err != domain.ErrBookingNotFound {
		t.Fatalf("expected ErrBookingNotFound, got %v", err)
	}
}

func TestFindBookingByEmail_Found(t *testing.T) {
	conf := domain.Conference{Name: "X", TotalTickets: 5, RemainingTickets: 5}
	repo := &fakeRepo{
		users: []domain.UserData{{FirstName: "Adi", Email: "a@a.com", NumberOfTickets: 1}},
	}
	svc := newService(conf, repo)

	u, err := svc.FindBookingByEmail("a@a.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.FirstName != "Adi" {
		t.Fatalf("got %s, want Adi", u.FirstName)
	}
}

func TestHealth_DelegatesToRepo(t *testing.T) {
	conf := domain.Conference{Name: "X", TotalTickets: 5, RemainingTickets: 5}
	repo := &fakeRepo{}
	svc := newService(conf, repo)

	if err := svc.Health(); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}
