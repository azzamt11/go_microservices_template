package repository

import (
	"context"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"gorm.io/gorm"
)

type PackageRepository interface {
	CreatePackage(ctx context.Context, pkg *model.Package) error
	GetPackageByID(id string) (*model.Package, error)
	GetPackageAll(page, limit int, filters model.PackageFilters) ([]model.Package, int64, error)
	GetPackageHome() ([]model.Package, error)
	UpdatePackage(pkg *model.Package) error
	DeletePackage(id string) error
}

type pcgRepository struct {
	DB *gorm.DB
}

func NewPackageRepository(db *gorm.DB) PackageRepository {
	return &pcgRepository{DB: db}
}

//////////////////////////////////////////////////////
// CREATE PACKAGE
//////////////////////////////////////////////////////

func (r *pcgRepository) CreatePackage(ctx context.Context, pkg *model.Package) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		if err := tx.Create(pkg).Error; err != nil {
			return err
		}

		return nil
	})
}

//////////////////////////////////////////////////////
// GET PACKAGE BY ID
//////////////////////////////////////////////////////

func (r *pcgRepository) GetPackageByID(id string) (*model.Package, error) {
	var pkg model.Package
	err := r.DB.Preload("BankAccounts").Preload("Accomodations").Preload("Itineraries").First(&pkg, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &pkg, err
}

//////////////////////////////////////////////////////
// PAGINATED PACKAGE LIST
//////////////////////////////////////////////////////

func (r *pcgRepository) GetPackageAll(page, limit int, filters model.PackageFilters) ([]model.Package, int64, error) {
	var packages []model.Package
	var count int64
	offset := (page - 1) * limit

	// Start building the query with the base model
	tx := r.DB.Model(&model.Package{})

	// --- 1. Apply Filters ---

	// 1. Date Spans (Assumes 'date' field in model.Package is filterable by date string)
	if filters.DateStart != "" {
		tx = tx.Where("date >= ?", filters.DateStart)
	}
	if filters.DateEnd != "" {
		tx = tx.Where("date <= ?", filters.DateEnd)
	}

	// 2. Preference Hotel (Requires joining Accomodations table)
	if filters.HotelPreference != "" {
		// Look for packages that have any related Accomodation matching the preference.
		// We use a join and filter on the Accomodations table.
		tx = tx.Joins("JOIN accomodations ON accomodations.package_id = packages.id").
			Where("accomodations.name ILIKE ? OR accomodations.type ILIKE ?",
						"%"+filters.HotelPreference+"%",
						"%"+filters.HotelPreference+"%").
			Group("packages.id") // Group by package ID to avoid duplicate results after JOIN
	}

	if filters.Category != "" {
		// Option 1: Using SQL string with single '='
		// tx = tx.Where("category = ?", filters.Category)

		// Option 2: Idiomatic GORM (Preferred for simple equality)
		tx = tx.Where("category = ?", filters.Category) // or tx = tx.Where(&model.Package{Category: filters.Category})
	}

	// 3. Price Range (Assumes 'original_price' field in model.Package)
	if filters.PriceMin > 0 {
		tx = tx.Where("original_price >= ?", filters.PriceMin)
	}
	if filters.PriceMax > 0 {
		tx = tx.Where("discounted_price <= ?", filters.PriceMax)
		tx = tx.Where("original_price <= ?", filters.PriceMax)
	}

	// 4. Include / Search Term (General text search on relevant fields)
	if filters.SearchTerm != "" {
		searchTerm := "%" + filters.SearchTerm + "%"
		tx = tx.Where(
			"packages.name ILIKE ? OR packages.location ILIKE ? OR packages.category ILIKE ?",
			searchTerm,
			searchTerm,
			searchTerm,
		)
	}

	// --- 2. Count Total Records (with all applied filters) ---
	if err := tx.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// --- 3. Apply Sort and Pagination ---
	orderClause := "created_at DESC" // Default sort
	switch filters.SortBy {
	case "price_asc":
		orderClause = "original_price_full ASC"
	case "price_desc":
		orderClause = "original_price_full DESC"
	case "date_asc":
		orderClause = "date ASC"
	case "date_desc":
		orderClause = "date DESC"
		// default: created_at DESC remains the fallback
	}

	// Apply final query execution
	err := tx.
		Order(orderClause).
		Limit(limit).
		Offset(offset).
		Preload("BankAccounts").
		Preload("Accomodations").
		Preload("Itineraries").
		Find(&packages).Error

	if err == gorm.ErrRecordNotFound {
		return nil, count, nil
	}

	return packages, count, err
}

//////////////////////////////////////////////////////
// GET 5 PACKAGE FOR HOMEPAGE DISPLAY
//////////////////////////////////////////////////////

func (r *pcgRepository) GetPackageHome() ([]model.Package, error) {
	var packages []model.Package

	err := r.DB.
		Limit(5).
		Preload("BankAccounts").
		Preload("Accomodations").
		Preload("Itineraries").
		Find(&packages).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return packages, err
}

func (r *pcgRepository) UpdatePackage(pkg *model.Package) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {

		// Update main package record
		if err := tx.Save(pkg).Error; err != nil {
			return err
		}

		// Delete existing Bank Accounts
		if err := tx.Where("package_id = ?", pkg.ID).
			Delete(&model.BankAccount{}).Error; err != nil {
			return err
		}

		// 🚨 FIX: Delete existing Accommodations before inserting new/modified ones
		if err := tx.Where("package_id = ?", pkg.ID).
			Delete(&model.Accomodation{}).Error; err != nil {
			return err
		}

		// 🚨 FIX: Delete existing Itineraries before inserting new/modified ones
		if err := tx.Where("package_id = ?", pkg.ID).
			Delete(&model.Itinerary{}).Error; err != nil {
			return err
		}

		// Insert new Bank Accounts
		if len(pkg.BankAccounts) > 0 {
			for i := range pkg.BankAccounts {
				pkg.BankAccounts[i].PackageID = pkg.ID
			}
			if err := tx.Create(&pkg.BankAccounts).Error; err != nil {
				return err
			}
		}

		// Insert new Accommodations
		if len(pkg.Accomodations) > 0 {
			for i := range pkg.Accomodations {
				pkg.Accomodations[i].PackageID = pkg.ID
			}
			if err := tx.Create(&pkg.Accomodations).Error; err != nil {
				return err
			}
		}

		// Insert new Itineraries
		if len(pkg.Itineraries) > 0 {
			for i := range pkg.Itineraries {
				pkg.Itineraries[i].PackageID = pkg.ID
			}
			if err := tx.Create(&pkg.Itineraries).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

//////////////////////////////////////////////////////
// DELETE PACKAGE BY ID
//////////////////////////////////////////////////////

func (r *pcgRepository) DeletePackage(id string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {

		// FIX 3: Use correct column name 'package_id'
		if err := tx.Where("package_id = ?", id).
			Delete(&model.BankAccount{}).Error; err != nil {
			return err
		}

		if err := tx.Where("package_id = ?", id).
			Delete(&model.Accomodation{}).Error; err != nil {
			return err
		}

		if err := tx.Where("package_id = ?", id).
			Delete(&model.Itinerary{}).Error; err != nil {
			return err
		}

		// Delete package record
		if err := tx.Delete(&model.Package{}, "id = ?", id).Error; err != nil {
			return err
		}

		return nil
	})
}
