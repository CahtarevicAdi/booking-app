package domain

type UserData struct {
	ID              uint `gorm:"primaryKey"`
	FirstName       string
	LastName        string
	Email           string
	NumberOfTickets uint
}

type Conference struct {
	ID               uint   `gorm:"primaryKey"`
	Name             string `gorm:"unique"`
	TotalTickets     uint
	RemainingTickets uint
}
