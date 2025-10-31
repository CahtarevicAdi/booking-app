package repository

import (
	"booking-app/internal/domain"
	"errors"

	"gorm.io/gorm"
)

type SQLiteConferenceRepository struct {
	db *gorm.DB
}

func NewSQLiteConferenceRepository(db *gorm.DB) *SQLiteConferenceRepository {
	return &SQLiteConferenceRepository{db: db}
}

func (r *SQLiteConferenceRepository) Get() (*domain.Conference, error) {
	var c domain.Conference
	if err := r.db.Limit(1).Find(&c).Error; err != nil {
		return nil, err
	}
	if c.ID == 0 {
		return nil, errors.New("conference not initialized")
	}
	return &c, nil
}

func (r *SQLiteConferenceRepository) Remaining() (uint, error) {
	var c domain.Conference
	if err := r.db.Select("remaining_tickets").Limit(1).Find(&c).Error; err != nil {
		return 0, err
	}
	return c.RemainingTickets, nil
}

func (r *SQLiteConferenceRepository) ReserveTickets(n uint) error {
	res := r.db.Model(&domain.Conference{}).
		Where("id = (SELECT id FROM conferences LIMIT 1) AND remaining_tickets >= ?", n).
		Update("remaining_tickets", gorm.Expr("remaining_tickets - ?", n))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrInvalidTicketNum
	}
	return nil
}
