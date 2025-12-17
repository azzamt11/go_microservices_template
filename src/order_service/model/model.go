package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- Database Models ---

type Info struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	BankIcon string    `json:"bank_icon"`
	UserName string    `json:"user_name"`
	Number   string    `json:"number"`
	BankName string    `json:"bank_name"`

	OrderID uint `gorm:"not null;column:package_id" json:"package_id"`
}

type Accomodation struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Type     string    `json:"type"`
	Name     string    `json:"name"`
	Detail   string    `json:"detail"`
	Location string    `json:"location"`

	OrderID uint `gorm:"not null;column:package_id" json:"package_id"`
}
type Order struct {
	gorm.Model
	PackageId       int    `json:"packageId"`
	Preference      string `json:"preference"`
	Address         string `json:"address"`
	PaymentMethodId string `json:"paymentMethodId"`
	Detail          string `json:"detail"`
	Infos           []Info `json:"infos"`

	UserID uuid.UUID `json:"userID"` //the reference for the Order
}

// --- API Response Structures ---

type DataWrapper struct {
	Date  time.Time   `json:"date"`
	Count int         `json:"count"`
	Items interface{} `json:"items"`
}

type HomeData struct {
	OrderData DataWrapper `json:"packageData"`
	Infos     []Info      `json:"infos"`
}

type APIResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Code    int         `json:"code"`
}

// For Pagination
type PaginatedOrderResponse struct {
	Date  time.Time `json:"date"`
	Count int       `json:"count"`
	Page  int       `json:"page"`
	Items []Order   `json:"items"`
}

type PaginatedAPIResponse struct {
	Data    PaginatedOrderResponse `json:"data"`
	Message string                 `json:"message"`
	Code    int                    `json:"code"`
}
