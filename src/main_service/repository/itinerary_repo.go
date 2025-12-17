package repository

import (
	"errors"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- 1. Updated Repository Interface ---
type ItineraryRepository interface {
	GetAllItinerarys() ([]model.Itinerary, error)
	GetItineraryByID(id uuid.UUID) (model.Itinerary, error)
	CreateItinerary(itinerary *model.Itinerary) error
	UpdateItinerary(id uuid.UUID, itinerary *model.Itinerary) error
	DeleteItinerary(id uuid.UUID) error
}

type ItineraryRepo struct {
	DB *gorm.DB
}

func NewItineraryRepo(db *gorm.DB) ItineraryRepository {
	return &ItineraryRepo{DB: db}
}

// GetAllItinerarys fetches all bank account records.
func (r *ItineraryRepo) GetAllItinerarys() ([]model.Itinerary, error) {
	var itinerarys []model.Itinerary

	// GORM will return nil error and an empty slice if no records are found.
	result := r.DB.Find(&itinerarys)

	if result.Error != nil {
		return nil, result.Error
	}

	return itinerarys, nil
}

// ----------------------------------------------------------------------

// CreateItinerary inserts a new bank account record.
func (r *ItineraryRepo) CreateItinerary(itinerary *model.Itinerary) error {
	result := r.DB.Create(itinerary)
	return result.Error
}

// ----------------------------------------------------------------------
// UpdateItinerary updates an existing bank account record by ID.
func (r *ItineraryRepo) UpdateItinerary(id uuid.UUID, itinerary *model.Itinerary) error {
	// Use Updates to only update non-zero fields in the model passed,
	// or use Session.Save() if you intend to update all fields.
	// We use Where().Updates() to specifically update the record matching the ID.
	result := r.DB.Model(&model.Itinerary{}).Where("id = ?", id).Updates(itinerary)

	if result.Error != nil {
		return result.Error
	}
	// Check if any row was actually updated
	if result.RowsAffected == 0 {
		return errors.New("bank account not found") // Custom error for not found
	}

	return nil
}

// GetItineraryByID fetches a single bank account record by ID.
func (r *ItineraryRepo) GetItineraryByID(id uuid.UUID) (model.Itinerary, error) {
	var itinerary model.Itinerary

	// Use First to retrieve a single record matching the ID.
	// If not found, it returns gorm.ErrRecordNotFound.
	result := r.DB.First(&itinerary, "id = ?", id)

	if result.Error != nil {
		return model.Itinerary{}, result.Error
	}

	return itinerary, nil
}

// ----------------------------------------------------------------------
// DeleteItinerary deletes a bank account record by ID.
func (r *ItineraryRepo) DeleteItinerary(id uuid.UUID) error {
	result := r.DB.Delete(&model.Itinerary{}, id)

	if result.Error != nil {
		return result.Error
	}
	// Check if any row was actually deleted
	if result.RowsAffected == 0 {
		return errors.New("bank account not found") // Custom error for not found
	}

	return nil
}
