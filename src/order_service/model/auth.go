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
