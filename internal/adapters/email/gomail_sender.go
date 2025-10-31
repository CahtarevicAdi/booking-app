package email

import (
	"booking-app/internal/domain"
	"booking-app/internal/ports"
	"fmt"
	"gopkg.in/gomail.v2"
	"io"
)

type MockGomailSender struct{}

func NewMockGomailSender() *MockGomailSender {
	return &MockGomailSender{}
}

func (m *MockGomailSender) SendTicket(user domain.UserData, pdfData []byte, fileName string) error {
	fmt.Println("===================================")
	fmt.Printf("MOCK EMAIL -> To: %s\n", user.Email)
	fmt.Printf("Subject: Your Conference Ticket\n")
	fmt.Printf("Attachment: %s (%d bytes)\n", fileName, len(pdfData))
	fmt.Printf("Hello %s %s, here is your ticket!\n", user.FirstName, user.LastName)
	fmt.Println("===================================")
	return nil
}

var _ ports.EmailSender = (*MockGomailSender)(nil)

type GomailSender struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func NewGomailSender(host string, port int, username, password, from string) *GomailSender {
	return &GomailSender{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	}
}

func (g *GomailSender) SendTicket(user domain.UserData, pdfData []byte, fileName string) error {
	m := gomail.NewMessage()

	m.SetHeader("From", g.From)
	m.SetHeader("To", user.Email)
	m.SetHeader("Subject", "Your Conference Ticket")
	m.SetHeader("text/plain", fmt.Sprintf("Hello %s %s,\n\nHere is your ticket for the event. \nEnjoy!\n",
		user.FirstName, user.LastName))

	m.Attach(fileName, gomail.SetCopyFunc(func(w io.Writer) error {
		_, err := w.Write(pdfData)
		return err
	}))

	d := gomail.NewDialer(g.Host, g.Port, g.Username, g.Password)
	return d.DialAndSend(m)
}

var _ ports.EmailSender = (*GomailSender)(nil)
