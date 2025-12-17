package repository

import (
	"errors"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- 1. Updated Repository Interface ---
type BankAccountRepository interface {
	GetAllBankAccounts() ([]model.BankAccount, error)
	GetBankAccountByID(id uuid.UUID) (model.BankAccount, error)
	CreateBankAccount(bankAccount *model.BankAccount) error
	UpdateBankAccount(id uuid.UUID, bankAccount *model.BankAccount) error
	DeleteBankAccount(id uuid.UUID) error
}

type BankAccountRepo struct {
	DB *gorm.DB
}

func NewBankAccountRepo(db *gorm.DB) BankAccountRepository {
	return &BankAccountRepo{DB: db}
}

// GetAllBankAccounts fetches all bank account records.
func (r *BankAccountRepo) GetAllBankAccounts() ([]model.BankAccount, error) {
	var bankAccounts []model.BankAccount

	// GORM will return nil error and an empty slice if no records are found.
	result := r.DB.Find(&bankAccounts)

	if result.Error != nil {
		return nil, result.Error
	}

	return bankAccounts, nil
}

// ----------------------------------------------------------------------

// CreateBankAccount inserts a new bank account record.
func (r *BankAccountRepo) CreateBankAccount(bankAccount *model.BankAccount) error {
	result := r.DB.Create(bankAccount)
	return result.Error
}

// ----------------------------------------------------------------------
// UpdateBankAccount updates an existing bank account record by ID.
func (r *BankAccountRepo) UpdateBankAccount(id uuid.UUID, bankAccount *model.BankAccount) error {
	// Use Updates to only update non-zero fields in the model passed,
	// or use Session.Save() if you intend to update all fields.
	// We use Where().Updates() to specifically update the record matching the ID.
	result := r.DB.Model(&model.BankAccount{}).Where("id = ?", id).Updates(bankAccount)

	if result.Error != nil {
		return result.Error
	}
	// Check if any row was actually updated
	if result.RowsAffected == 0 {
		return errors.New("bank account not found") // Custom error for not found
	}

	return nil
}

// GetBankAccountByID fetches a single bank account record by ID.
func (r *BankAccountRepo) GetBankAccountByID(id uuid.UUID) (model.BankAccount, error) {
	var bankAccount model.BankAccount

	// Use First to retrieve a single record matching the ID.
	// If not found, it returns gorm.ErrRecordNotFound.
	result := r.DB.First(&bankAccount, "id = ?", id)

	if result.Error != nil {
		return model.BankAccount{}, result.Error
	}

	return bankAccount, nil
}

// ----------------------------------------------------------------------
// DeleteBankAccount deletes a bank account record by ID.
func (r *BankAccountRepo) DeleteBankAccount(id uuid.UUID) error {
	result := r.DB.Delete(&model.BankAccount{}, id)

	if result.Error != nil {
		return result.Error
	}
	// Check if any row was actually deleted
	if result.RowsAffected == 0 {
		return errors.New("bank account not found") // Custom error for not found
	}

	return nil
}
