package repository

import (
	"errors"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- 1. Updated Repository Interface ---
type AccomodationRepository interface {
	GetAllAccomodations() ([]model.Accomodation, error)
	GetAccomodationByID(id uuid.UUID) (model.Accomodation, error)
	CreateAccomodation(accomodation *model.Accomodation) error
	UpdateAccomodation(id uuid.UUID, accomodation *model.Accomodation) error
	DeleteAccomodation(id uuid.UUID) error
}

type AccomodationRepo struct {
	DB *gorm.DB
}

func NewAccomodationRepo(db *gorm.DB) AccomodationRepository {
	return &AccomodationRepo{DB: db}
}

// GetAllAccomodations fetches all bank account records.
func (r *AccomodationRepo) GetAllAccomodations() ([]model.Accomodation, error) {
	var accomodations []model.Accomodation

	// GORM will return nil error and an empty slice if no records are found.
	result := r.DB.Find(&accomodations)

	if result.Error != nil {
		return nil, result.Error
	}

	return accomodations, nil
}

// ----------------------------------------------------------------------

// CreateAccomodation inserts a new bank account record.
func (r *AccomodationRepo) CreateAccomodation(accomodation *model.Accomodation) error {
	result := r.DB.Create(accomodation)
	return result.Error
}

// ----------------------------------------------------------------------
// UpdateAccomodation updates an existing bank account record by ID.
func (r *AccomodationRepo) UpdateAccomodation(id uuid.UUID, accomodation *model.Accomodation) error {
	// Use Updates to only update non-zero fields in the model passed,
	// or use Session.Save() if you intend to update all fields.
	// We use Where().Updates() to specifically update the record matching the ID.
	result := r.DB.Model(&model.Accomodation{}).Where("id = ?", id).Updates(accomodation)

	if result.Error != nil {
		return result.Error
	}
	// Check if any row was actually updated
	if result.RowsAffected == 0 {
		return errors.New("bank account not found") // Custom error for not found
	}

	return nil
}

// GetAccomodationByID fetches a single bank account record by ID.
func (r *AccomodationRepo) GetAccomodationByID(id uuid.UUID) (model.Accomodation, error) {
	var accomodation model.Accomodation

	// Use First to retrieve a single record matching the ID.
	// If not found, it returns gorm.ErrRecordNotFound.
	result := r.DB.First(&accomodation, "id = ?", id)

	if result.Error != nil {
		return model.Accomodation{}, result.Error
	}

	return accomodation, nil
}

// ----------------------------------------------------------------------
// DeleteAccomodation deletes a bank account record by ID.
func (r *AccomodationRepo) DeleteAccomodation(id uuid.UUID) error {
	result := r.DB.Delete(&model.Accomodation{}, id)

	if result.Error != nil {
		return result.Error
	}
	// Check if any row was actually deleted
	if result.RowsAffected == 0 {
		return errors.New("bank account not found") // Custom error for not found
	}

	return nil
}
