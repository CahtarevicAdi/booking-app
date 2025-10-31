package httpapi

import (
	"booking-app/internal/domain"
	"booking-app/internal/ports"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"path/filepath"
)

type BookingHandler struct {
	svc ports.BookingService
}

func NewBookingHandler(svc ports.BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

type createBookingRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Tickets   uint   `json:"tickets" binding:"required,gt=0"`
}

func (h *BookingHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	var req createBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := domain.UserData{
		FirstName:       req.FirstName,
		LastName:        req.LastName,
		Email:           req.Email,
		NumberOfTickets: req.Tickets,
	}

	if err := h.svc.BookTicket(user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fileName := fmt.Sprintf("%s_%s_ticket.pdf", req.FirstName, req.LastName)
	c.JSON(http.StatusOK, gin.H{
		"message":           "Booking successful",
		"first_name":        req.FirstName,
		"last_name":         req.LastName,
		"tickets":           req.Tickets,
		"pdf_path":          filepath.ToSlash(filepath.Join("tickets", fileName)),
		"remaining_tickets": h.svc.GetRemainingTickets(),
	})
}

func (h *BookingHandler) ListBookings(c *gin.Context) {
	items := h.svc.ListBookings()
	c.JSON(http.StatusOK, gin.H{
		"total":             len(items),
		"remaining_tickets": h.svc.GetRemainingTickets(),
		"items":             items,
	})
}

func (h *BookingHandler) GetBookingByEmail(c *gin.Context) {
	email := c.Param("email")
	booking, err := h.svc.FindBookingByEmail(email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, booking)
}

func (h *BookingHandler) GetTicketFile(c *gin.Context) {
	fileName := c.Param("fileName")
	filePath := filepath.Join("tickets", fileName)
	c.FileAttachment(filePath, fileName)
}

func NewRouter(h *BookingHandler, allowedOrigins []string) *gin.Engine {
	r := gin.New()
	z, _ := zap.NewDevelopment()
	r.Use(RequestID(), ZapLogger(z), Recovery(z))
	r.Use(CORSMiddleware(allowedOrigins))
	r.Use(SecurityHeaders())

	r.GET("/health", h.Health)
	r.GET("/ready", h.Readiness)
	r.POST("/bookings", h.CreateBooking)
	r.GET("/bookings", h.ListBookings)
	r.GET("/bookings/:email", h.GetBookingByEmail)
	r.GET("/tickets/:fileName", h.GetTicketFile)

	return r
}

func (h *BookingHandler) Readiness(c *gin.Context) {
	if err := h.svc.Health(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
