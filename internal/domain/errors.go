package domain

import "errors"

var (
	ErrInvalidTicketNum = errors.New("invalid number of tickets")
	ErrBookingNotFound  = errors.New("booking not found")
)
