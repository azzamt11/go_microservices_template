package repository

import (
	"context"
	"fmt"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"gorm.io/gorm"
)

type ContentRepository interface {
	CreateContent(ctx context.Context, cnt *model.Content) error
	GetContentByID(id string) (*model.Content, error)
	GetContentAll(page, limit int, filters model.ContentFilters) ([]model.Content, int64, error)
	GetContentHome() ([]model.Content, error)
	UpdateContent(cnt *model.Content) error
	DeleteContent(id string) error

	// New Like Methods
	CreateLike(ctx context.Context, like *model.Like) error
	DeleteLike(contentID string, userID string) error

	// New Comment Methods
	CreateComment(ctx context.Context, comment *model.Comment) error
	UpdateComment(comment *model.Comment) error
	DeleteComment(id string) error
}

type cntRepository struct {
	DB *gorm.DB
}

func NewContentRepository(db *gorm.DB) ContentRepository {
	return &cntRepository{DB: db}
}

func (r *cntRepository) CreateContent(ctx context.Context, cnt *model.Content) error {
	// ... (Transaction and Step 1 are the same)
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// 1. Save the Content record first
		if err := tx.Omit("Packages", "Users").Create(cnt).Error; err != nil {
			return err
		}

		// --- 2. Handle Packages Association ---
		if len(cnt.PackageIDs) > 0 {
			var packages []model.Package
			// Fetch the related Package models based on the incoming IDs
			if err := tx.Where("id IN ?", cnt.PackageIDs).Find(&packages).Error; err != nil {
				return err
			}

			// ⚠️ Validation Check: Did we find all the IDs the user provided?
			if len(packages) != len(cnt.PackageIDs) {
				// You could customize this error to be more specific, e.g., "One or more Package IDs were invalid."
				return fmt.Errorf("could not find all specified packages for association")
			}

			// Associate the found Packages
			if err := tx.Model(cnt).Association("Packages").Append(packages); err != nil {
				return err
			}
		}

		// --- 3. Handle Users Association ---
		if len(cnt.UserIDs) > 0 {
			var users []model.User
			// Fetch the related User models based on the incoming IDs
			if err := tx.Where("id IN ?", cnt.UserIDs).Find(&users).Error; err != nil {
				return err
			}

			// ⚠️ Validation Check: Did we find all the IDs the user provided?
			if len(users) != len(cnt.UserIDs) {
				return fmt.Errorf("could not find all specified users for association")
			}

			// Associate the found Users
			if err := tx.Model(cnt).Association("Users").Append(users); err != nil {
				return err
			}
		}

		return nil // Transaction success
	})
}

func (r *cntRepository) GetContentByID(id string) (*model.Content, error) {
	var cnt model.Content
	err := r.DB.Preload("Likes").Preload("Comments").First(&cnt, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &cnt, err
}

func (r *cntRepository) GetContentAll(page, limit int, filters model.ContentFilters) ([]model.Content, int64, error) {
	var contents []model.Content
	var count int64
	offset := (page - 1) * limit

	tx := r.DB.Model(&model.Content{})

	// --- 1. Apply Filters ---

	if filters.DateStart != "" {
		tx = tx.Where("date >= ?", filters.DateStart)
	}
	if filters.DateEnd != "" {
		tx = tx.Where("date <= ?", filters.DateEnd)
	}

	// 👇 ADDED: Apply the Category filter
	if filters.Category != "" {
		tx = tx.Where("category = ?", filters.Category)
	}

	if filters.Type != "" {
		tx = tx.Where("type = ?", filters.Type)
	}

	if filters.SearchTerm != "" {
		searchTerm := "%" + filters.SearchTerm + "%"
		tx = tx.Where(
			"contents.name ILIKE ? OR contents.location ILIKE ? OR contents.category ILIKE ?",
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
	case "date_asc":
		orderClause = "date ASC"
	case "date_desc":
		orderClause = "date DESC"
	}

	err := tx.
		Order(orderClause).
		Limit(limit).
		Offset(offset).
		Preload("Likes").
		Preload("Comments").
		Find(&contents).Error

	if err == gorm.ErrRecordNotFound {
		return nil, count, nil
	}

	return contents, count, err
}

func (r *cntRepository) GetContentHome() ([]model.Content, error) {
	var contents []model.Content

	err := r.DB.
		Limit(5).
		Preload("Likes").
		Preload("Comments").
		Find(&contents).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return contents, err
}

func (r *cntRepository) UpdateContent(cnt *model.Content) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(cnt).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *cntRepository) DeleteContent(id string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// Delete related Likes
		if err := tx.Where("content_id = ?", id).
			Delete(&model.Like{}).Error; err != nil {
			return err
		}

		// Delete related Comments
		if err := tx.Where("content_id = ?", id).
			Delete(&model.Comment{}).Error; err != nil {
			return err
		}

		// Delete content record
		if err := tx.Delete(&model.Content{}, "id = ?", id).Error; err != nil {
			return err
		}

		return nil
	})
}

// ----------------------------------------------------------------------
// NEW LIKE FUNCTIONS
// ----------------------------------------------------------------------

// CreateLike inserts a new like record into the database.
func (r *cntRepository) CreateLike(ctx context.Context, like *model.Like) error {
	// Simple create operation within a transaction for safety
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Use FirstOrCreate to prevent duplicate likes if your model allows it,
		// otherwise, just use Create. Assuming basic Create here.
		if err := tx.Create(like).Error; err != nil {
			return err
		}
		return nil
	})
}

// DeleteLike removes a specific like identified by ContentID and UserID.
func (r *cntRepository) DeleteLike(contentID string, userID string) error {
	// Simple delete operation within a transaction
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// Delete the like where both ContentID and UserID match.
		result := tx.Where("content_id = ? AND user_id = ?", contentID, userID).
			Delete(&model.Like{})

		if result.Error != nil {
			return result.Error
		}

		// Optional: Check if a record was actually deleted
		if result.RowsAffected == 0 {
			// You may choose to return an error like gorm.ErrRecordNotFound here if the deletion of a non-existent
			// record should be flagged as an issue.
		}

		return nil
	})
}

// ----------------------------------------------------------------------
// NEW COMMENT FUNCTIONS
// ----------------------------------------------------------------------

// CreateComment inserts a new comment record into the database.
func (r *cntRepository) CreateComment(ctx context.Context, comment *model.Comment) error {
	// Simple create operation within a transaction for safety
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(comment).Error; err != nil {
			return err
		}
		return nil
	})
}

// UpdateComment updates an existing comment record.
// It assumes the model.Comment struct has the primary key (ID) set.
func (r *cntRepository) UpdateComment(comment *model.Comment) error {
	// Simple update operation within a transaction
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// Using Save() will update all fields, including zero values.
		// Use Select() or Omit() if you only want to update specific fields.
		if err := tx.Save(comment).Error; err != nil {
			return err
		}
		return nil
	})
}

// DeleteComment removes a comment by its ID.
func (r *cntRepository) DeleteComment(id string) error {
	// Simple delete operation within a transaction
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// Find the comment first if you need to perform additional checks (e.g., authorization)
		// Here, we just delete directly by ID.
		result := tx.Delete(&model.Comment{}, "id = ?", id)

		if result.Error != nil {
			return result.Error
		}

		// If you require confirmation that the comment existed before deletion:
		// if result.RowsAffected == 0 {
		// 	return gorm.ErrRecordNotFound
		// }

		return nil
	})
}
