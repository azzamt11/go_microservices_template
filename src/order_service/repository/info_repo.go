package repository

import (
	"errors"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- 1. Updated Repository Interface ---
type InfoRepository interface {
	GetAllInfos() ([]model.Info, error)
	GetInfoByID(id uuid.UUID) (model.Info, error)
	CreateInfo(info *model.Info) error
	UpdateInfo(id uuid.UUID, info *model.Info) error
	DeleteInfo(id uuid.UUID) error
}

type InfoRepo struct {
	DB *gorm.DB
}

func NewInfoRepo(db *gorm.DB) InfoRepository {
	return &InfoRepo{DB: db}
}

// GetAllInfos fetches all bank account records.
func (r *InfoRepo) GetAllInfos() ([]model.Info, error) {
	var infos []model.Info

	// GORM will return nil error and an empty slice if no records are found.
	result := r.DB.Find(&infos)

	if result.Error != nil {
		return nil, result.Error
	}

	return infos, nil
}

// ----------------------------------------------------------------------

// CreateInfo inserts a new bank account record.
func (r *InfoRepo) CreateInfo(info *model.Info) error {
	result := r.DB.Create(info)
	return result.Error
}

// ----------------------------------------------------------------------
// UpdateInfo updates an existing bank account record by ID.
func (r *InfoRepo) UpdateInfo(id uuid.UUID, info *model.Info) error {
	// Use Updates to only update non-zero fields in the model passed,
	// or use Session.Save() if you intend to update all fields.
	// We use Where().Updates() to specifically update the record matching the ID.
	result := r.DB.Model(&model.Info{}).Where("id = ?", id).Updates(info)

	if result.Error != nil {
		return result.Error
	}
	// Check if any row was actually updated
	if result.RowsAffected == 0 {
		return errors.New("bank account not found") // Custom error for not found
	}

	return nil
}

// GetInfoByID fetches a single bank account record by ID.
func (r *InfoRepo) GetInfoByID(id uuid.UUID) (model.Info, error) {
	var info model.Info

	// Use First to retrieve a single record matching the ID.
	// If not found, it returns gorm.ErrRecordNotFound.
	result := r.DB.First(&info, "id = ?", id)

	if result.Error != nil {
		return model.Info{}, result.Error
	}

	return info, nil
}

// ----------------------------------------------------------------------
// DeleteInfo deletes a bank account record by ID.
func (r *InfoRepo) DeleteInfo(id uuid.UUID) error {
	result := r.DB.Delete(&model.Info{}, id)

	if result.Error != nil {
		return result.Error
	}
	// Check if any row was actually deleted
	if result.RowsAffected == 0 {
		return errors.New("bank account not found") // Custom error for not found
	}

	return nil
}
