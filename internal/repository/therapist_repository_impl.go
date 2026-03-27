package repository

import (
	"context"
	"errors"

	"github.com/elvis902/physio-backend/internal/domain"
	"gorm.io/gorm"
)

type therapistRepository struct {
	db *gorm.DB
}

func NewTherapistRepository(db *gorm.DB) TherapistRepository {
	return &therapistRepository{db: db}
}

func (r *therapistRepository) GetBalanceByTherapistID(ctx context.Context, therapistID uint64) (*domain.TherapistBalance, error) {
	var balance domain.TherapistBalance
	err := r.db.WithContext(ctx).Where("therapist_id = ?", therapistID).First(&balance).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil balance for not found
		}
		return nil, err
	}
	return &balance, nil
}
