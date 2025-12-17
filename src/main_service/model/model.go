package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- Database Models ---

type BankAccount struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	BankIcon string    `json:"bank_icon"`
	UserName string    `json:"user_name"`
	Number   string    `json:"number"`
	BankName string    `json:"bank_name"`

	PackageID uint `gorm:"not null;column:package_id" json:"package_id"`
}

type Accomodation struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Type     string    `json:"type"`
	Name     string    `json:"name"`
	Detail   string    `json:"detail"`
	Location string    `json:"location"`

	PackageID uint `gorm:"not null;column:package_id" json:"package_id"`
}

type Itinerary struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Type      string    `json:"type"`
	Name      string    `json:"name"`
	Detail    string    `json:"detail"`
	Location  string    `json:"location"`
	StartTime string    `json:"startTime"`
	EndTime   string    `json:"endTime"`
	StartDate string    `json:"startDate"`
	EndDate   string    `json:"endDate"`

	PackageID uint `gorm:"not null;column:package_id" json:"package_id"`
}
type Package struct {
	gorm.Model
	Name                      string         `json:"name"`
	Image                     string         `json:"image"`
	Date                      time.Time      `json:"date"`
	Location                  string         `json:"location"`
	Transportation            string         `json:"transportation"`
	Duration                  int64          `json:"duration"`
	URL                       string         `json:"url,omitempty"`
	Rating                    int            `json:"rating"`
	IsPromo                   bool           `json:"isPromo"`
	Category                  string         `json:"category"`
	Organizer                 string         `json:"organizer"`
	BankAccounts              []BankAccount  `gorm:"foreignKey:PackageID;constraint:OnDelete:CASCADE"`
	OriginalPrice             float64        `json:"originalPrice"`
	OriginalExponent          int            `json:"originalExponent"`
	DiscountedPrice           float64        `json:"discountedPrice"`
	DiscountedExponent        int            `json:"discountedExponent"`
	Accomodations             []Accomodation `gorm:"foreignKey:PackageID;constraint:OnDelete:CASCADE"`
	Itineraries               []Itinerary    `gorm:"foreignKey:PackageID;constraint:OnDelete:CASCADE"`
	Information               bool           `json:"information"`
	IncludePassport           bool           `json:"includePassport"`
	IncludeVaccination        bool           `json:"includeVaccination"`
	IncludeLugageOverload     bool           `json:"includeLugageOverload"`
	IncludeEquipment          bool           `json:"includeEquipment"`
	IncludeFullACBuss         bool           `json:"includeFullACBuss"`
	IncludeMuthawif           bool           `json:"includeMuthawif"`
	IncludeTourLeader         bool           `json:"includeTourLeader"`
	IncludeHotel              bool           `json:"includeHotel"`
	IncludeAirplaneTicket2Way bool           `json:"includeAirplaneTicket2Way"`
	IncludeAirplaneTicket     bool           `json:"includeAirplaneTicket"`
	IncludeEating             bool           `json:"includeEating3"`
	IncludeVisa               bool           `json:"includeVisa"`
	IncludeSpecialGuide       bool           `json:"includeSpecialGuide"`
	IncludeTranslator         bool           `json:"includeTranslator"`
	IncludeHealthService      bool           `json:"includeHealthService"`
	IncludeExtraTour          bool           `json:"includeExtraTour"`
	IncludeGroupCar           bool           `json:"includeGroupCar"`
	IncludeSouvenir           bool           `json:"includeSouvenir"`
	IncludeSnack              bool           `json:"includeSnack"`
	IncludeVoucher            bool           `json:"includeVoucher"`
	IncludeSecurity           bool           `json:"includeSecurity"`
	Detail                    string         `json:"detail"`
	Contents                  []Content      `gorm:"many2many:content_packages;" json:"-"`
}

type PackageFilters struct {
	DateStart       string  // Filter for package's departure/start date >= this date (YYYY-MM-DD)
	DateEnd         string  // Filter for package's departure/start date <= this date (YYYY-MM-DD)
	HotelPreference string  // Filter by matching Accomodation Name or Type
	Category        string  // Filter by matching Category
	PriceMin        float64 // Filter by OriginalPriceFull >= this value
	PriceMax        float64 // Filter by OriginalPriceFull <= this value
	SortBy          string  // e.g., "price_asc", "price_desc", "date_asc", "date_desc"
	SearchTerm      string  // General text search (for 'include' functionality on name, location, category)
}

type Like struct {
	ID     uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID string    `json:"userID"`

	// FIX REQUIRED: ContentID must be uint and correctly tagged
	ContentID uint `gorm:"not null;column:content_id" json:"content_id"`
}

type Comment struct {
	ID     uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID string    `json:"userId"`
	Text   string    `json:"text"`
	Detail string    `json:"detail"`

	// FIX REQUIRED: ContentID must be uint and correctly tagged
	ContentID uint `gorm:"not null;column:content_id" json:"content_id"`
}

type Content struct {
	gorm.Model
	Name         string      `json:"name"`
	Image        string      `json:"image"`
	Date         time.Time   `json:"date"`
	Duration     int64       `json:"duration"`
	URL          string      `json:"url,omitempty"`
	ThumbnailURL string      `json:"thumbnailUrl,omitempty"`
	Description  string      `json:"description"`
	Rating       int         `json:"rating"`
	Category     string      `json:"category"`
	Type         string      `json:"type"`
	Comments     []Comment   `gorm:"foreignKey:ContentID;constraint:OnDelete:CASCADE"`
	Likes        []Like      `gorm:"foreignKey:ContentID;constraint:OnDelete:CASCADE"`
	Packages     []Package   `gorm:"many2many:content_packages;" json:"-"`
	PackageIDs   []uint      `json:"packageIds" gorm:"-"`
	Users        []User      `gorm:"many2many:content_contributors;" json:"-"`
	UserIDs      []uuid.UUID `json:"userIds" gorm:"-"`
}

type ContentFilters struct {
	DateStart  string // Filter for package's departure/start date >= this date (YYYY-MM-DD)
	DateEnd    string // Filter for package's departure/start date <= this date (YYYY-MM-DD)
	SortBy     string // e.g., "price_asc", "price_desc", "date_asc", "date_desc"
	Category   string
	SearchTerm string // General text search (for 'include' functionality on name, location, category)
	Type       string // General text type (for 'include' functionality on name, location, category)
}

// --- API Response Structures ---

type DataWrapper struct {
	Date  time.Time   `json:"date"`
	Count int         `json:"count"`
	Items interface{} `json:"items"`
}

type HomeData struct {
	PackageData  DataWrapper   `json:"packageData"`
	YouTubeData  DataWrapper   `json:"youtubeData"`
	BankAccounts []BankAccount `json:"bankAccounts"`
	Contents     []Content     `json:"contents"`
}

type APIResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Code    int         `json:"code"`
}

// For Pagination
type PaginatedPackageResponse struct {
	Date  time.Time `json:"date"`
	Count int       `json:"count"`
	Page  int       `json:"page"`
	Items []Package `json:"items"`
}

type PaginatedContentResponse struct {
	Date       time.Time `json:"date"`
	Count      int       `json:"count"`
	Page       int       `json:"page"`
	TotalCount int64     `json:"totalCount"`
	Items      []Content `json:"items"`
}

type PaginatedAPIResponse struct {
	Data    PaginatedPackageResponse `json:"data"`
	Message string                   `json:"message"`
	Code    int                      `json:"code"`
}

type PaginatedContentAPIResponse struct {
	Data    PaginatedContentResponse `json:"data"`
	Message string                   `json:"message"`
	Code    int                      `json:"code"`
}
