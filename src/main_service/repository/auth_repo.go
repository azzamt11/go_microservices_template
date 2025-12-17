package repository

import (
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- UPDATED INTERFACE ---
type AuthRepository interface {
	CreateUser(user *model.User) error
	GetUserByEmail(email string) (*model.User, error)
	// Existing functions
	GetUserByID(id uuid.UUID) (*model.User, error)
	UpdateUserRole(id uuid.UUID, newRole model.Role) error

	// NEW REQUIRED FUNCTION
	GetAllUsers() ([]model.User, error)
	GetAllUsersPaginated(page int, pageSize int) ([]model.User, int64, error)
}

// -------------------------

type authRepo struct {
	DB *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepo{DB: db}
}

func (r *authRepo) CreateUser(user *model.User) error {
	return r.DB.Create(user).Error
}

func (r *authRepo) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// --- IMPLEMENTATION OF EXISTING FUNCTIONS ---

// GetUserByID retrieves a user based on their UUID.
func (r *authRepo) GetUserByID(id uuid.UUID) (*model.User, error) {
	var user model.User
	// Assuming the model.User struct has a field named 'ID' which is the primary key.
	if err := r.DB.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUserRole updates the Role field for a specific user ID.
func (r *authRepo) UpdateUserRole(id uuid.UUID, newRole model.Role) error {
	// GORM update query: UPDATE users SET role = newRole WHERE id = id
	result := r.DB.Model(&model.User{}).
		Where("id = ?", id).
		Update("role", newRole)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

// --- IMPLEMENTATION OF NEW FUNCTION ---

// GetAllUsers retrieves all users from the database.
func (r *authRepo) GetAllUsers() ([]model.User, error) {
	var users []model.User

	// GORM Find query: SELECT * FROM users
	if err := r.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// GetAllUsersPaginated retrieves users with pagination.
// Returns a slice of users, the total count, and an error.
func (r *authRepo) GetAllUsersPaginated(page int, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	var totalCount int64

	// 1. Basic sanity checks for pagination parameters
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10 // Default page size
	}

	// 2. Calculate the offset
	offset := (page - 1) * pageSize

	// 3. Get the total count of all records
	// Use the model directly for counting, ignoring the limit/offset conditions.
	if err := r.DB.Model(&model.User{}).Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	// Check if the page is beyond the total number of records
	if offset >= int(totalCount) && totalCount > 0 {
		// Return an empty list if offset is out of bounds (optional: could also return an error)
		return []model.User{}, totalCount, nil
	}

	// 4. Fetch the paginated results
	// Order by CreatedAt descending (or ID) to show latest users first
	if err := r.DB.Limit(pageSize).Offset(offset).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, totalCount, nil
}
