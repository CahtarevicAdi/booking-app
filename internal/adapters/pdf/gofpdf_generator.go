package pdf

import (
	"fmt"
	"os"
	"path/filepath"

	"booking-app/internal/domain"
	"booking-app/internal/ports"

	"github.com/jung-kurt/gofpdf"
	"github.com/skip2/go-qrcode"
)

type GoFPDFGenerator struct{}

func NewGoFPDFGenerator() *GoFPDFGenerator {
	return &GoFPDFGenerator{}
}

func (g *GoFPDFGenerator) GenerateTicket(user domain.UserData) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Conference Ticket")
	pdf.Ln(12)
	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Name: "+user.FirstName+" "+user.LastName)
	pdf.Ln(10)
	pdf.Cell(40, 10, "Email: "+user.Email)
	pdf.Ln(10)
	pdf.Cell(40, 10, "Number of tickets: "+fmt.Sprintf("%d", user.NumberOfTickets))
	pdf.Ln(20)

	qrContent := fmt.Sprintf("%s %s | %s | Tickets: %d",
		user.FirstName, user.LastName, user.Email, user.NumberOfTickets)
	tmpDir := os.TempDir()
	qrFile := filepath.Join(tmpDir, fmt.Sprintf("%s_%s_qr.png", user.FirstName, user.LastName))

	if err := qrcode.WriteFile(qrContent, qrcode.Medium, 256, qrFile); err != nil {
		return nil, err
	}

	pdf.ImageOptions(qrFile, 20, 80, 40, 40, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")

	if _, err := os.Stat("tickets"); os.IsNotExist(err) {
		_ = os.Mkdir("tickets", os.ModePerm)
	}

	fileName := fmt.Sprintf("%s_%s_ticket.pdf", user.FirstName, user.LastName)
	filePath := filepath.Join("tickets", fileName)

	if err := pdf.OutputFileAndClose(filePath); err != nil {
		_ = os.Remove(qrFile)
		return nil, err
	}

	_ = os.Remove(qrFile)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return data, nil
}

var _ ports.PDFGenerator = (*GoFPDFGenerator)(nil)
