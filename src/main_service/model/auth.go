package model

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleUser       Role = "USER"
	RoleAdmin      Role = "ADMIN"
	RoleSuperAdmin Role = "SUPERADMIN"
)

type User struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name           string    `json:"name"`
	Email          string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash   string    `json:"-"`
	Phone          string    `json:"phone"`
	ProfilePicture string    `json:"profile_picture"`
	Role           Role      `gorm:"type:varchar(20);default:'USER'" json:"role"`
	CreatedAt      time.Time `json:"created_at"`
}

// UserResponse is the DTO (Data Transfer Object) used for public API output.
// It excludes sensitive fields like PasswordHash.
type UserResponse struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	Phone          string    `json:"phone"`
	ProfilePicture string    `json:"profile_picture"`
	Role           Role      `json:"role"`
	CreatedAt      time.Time `json:"created_at"`
}

// PaginatedUserResponse wraps a list of UserResponse objects with pagination metadata.
type PaginatedUserResponse struct {
	Date       time.Time      `json:"date"`
	Count      int            `json:"count"`      // Items on this page (len(Items))
	Page       int            `json:"page"`       // Current page number
	PageSize   int            `json:"pageSize"`   // Added for clarity
	TotalCount int64          `json:"totalCount"` // Total items across all pages
	Items      []UserResponse `json:"items"`
}
