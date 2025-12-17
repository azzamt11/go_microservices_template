package repository

import (
	"context"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, pkg *model.Order) error
	GetOrderByID(id string, userID uuid.UUID) (*model.Order, error)
	GetOrderAll(userID uuid.UUID, page, limit int) ([]model.Order, int64, error)
	UpdateOrder(pkg *model.Order, userID uuid.UUID) error // Correct signature
	DeleteOrder(id string, userID uuid.UUID) error        // Correct signature

	//Admin Access
	GetAllOrdersPaginated(page, limit int) ([]model.Order, int64, error)
}

type pcgRepository struct {
	DB *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &pcgRepository{DB: db}
}

//////////////////////////////////////////////////////
// CREATE ORDER
//////////////////////////////////////////////////////

func (r *pcgRepository) CreateOrder(ctx context.Context, pkg *model.Order) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		if err := tx.Create(pkg).Error; err != nil {
			return err
		}

		return nil
	})
}

//////////////////////////////////////////////////////
// GET ORDER BY ID (Ownership Check)
//////////////////////////////////////////////////////

func (r *pcgRepository) GetOrderByID(id string, userID uuid.UUID) (*model.Order, error) {
	var order model.Order
	err := r.DB.
		Preload("Infos").
		Preload("Accomodations").
		Where("id = ? AND user_id = ?", id, userID). // Enforce ownership
		First(&order).Error

	return &order, err
}

//////////////////////////////////////////////////////
// PAGINATED ORDER LIST (Ownership Check)
//////////////////////////////////////////////////////

func (r *pcgRepository) GetOrderAll(userID uuid.UUID, page, limit int) ([]model.Order, int64, error) {
	var orders []model.Order
	var totalCount int64

	// 1. Count total records, filtered by UserID
	if err := r.DB.Model(&model.Order{}).Where("user_id = ?", userID).Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit

	// 2. Fetch orders, filtered by UserID
	err := r.DB.
		Preload("Infos").
		Preload("Accomodations").
		Where("user_id = ?", userID). // Enforce ownership
		Limit(limit).
		Offset(offset).
		Find(&orders).Error

	return orders, totalCount, err
}

//////////////////////////////////////////////////////
// UPDATE ORDER (Ownership Check)
//////////////////////////////////////////////////////

// FIX 1: Corrected function signature to include userID
func (r *pcgRepository) UpdateOrder(order *model.Order, userID uuid.UUID) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {

		// FIX 2: Update the main order record, filtered by ID AND UserID
		// This ensures only the owner can update their order.
		result := tx.Model(&model.Order{}).Where("id = ? AND user_id = ?", order.ID, userID).Updates(order)

		if result.Error != nil {
			return result.Error
		}

		// Security Check: If no rows were updated, the record was not found or does not belong to the user
		if result.RowsAffected == 0 {
			// This covers both "not found" and "unauthorized access" for update
			return gorm.ErrRecordNotFound
		}

		// Delete existing Infos (This is needed for clearing dependent records)
		if err := tx.Where("order_id = ?", order.ID).
			Delete(&model.Info{}).Error; err != nil {
			return err
		}

		// Delete existing Accommodations
		if err := tx.Where("order_id = ?", order.ID).
			Delete(&model.Accomodation{}).Error; err != nil {
			return err
		}

		// Insert new Infos
		if len(order.Infos) > 0 {
			for i := range order.Infos {
				order.Infos[i].OrderID = order.ID
			}
			if err := tx.Create(&order.Infos).Error; err != nil {
				return err
			}
		}

		// NOTE: You are deleting Accommodations but not inserting new ones.
		// If you intend to update accommodations, you need to add an insert block here.

		return nil
	})
}

//////////////////////////////////////////////////////
// DELETE ORDER BY ID (Ownership Check)
//////////////////////////////////////////////////////

// FIX 1: Corrected function signature to include userID
func (r *pcgRepository) DeleteOrder(id string, userID uuid.UUID) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {

		// Delete dependent records first (Infos and Accomodations)
		if err := tx.Where("order_id = ?", id).
			Delete(&model.Info{}).Error; err != nil {
			return err
		}

		if err := tx.Where("order_id = ?", id).
			Delete(&model.Accomodation{}).Error; err != nil {
			return err
		}

		// FIX 2: Delete order record with ownership check
		// This ensures only the owner can delete the order.
		result := tx.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Order{})

		if result.Error != nil {
			return result.Error
		}

		// Security Check: If no rows were deleted, the record was not found or does not belong to the user
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})
}

//////////////////////////////////////////////////////
// GET ALL ORDERS PAGINATED (FOR ADMIN)
//////////////////////////////////////////////////////

func (r *pcgRepository) GetAllOrdersPaginated(page, limit int) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	// Count total records
	r.DB.Model(&model.Order{}).Count(&total)

	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	err := r.DB.
		Limit(limit).
		Offset(offset).
		Preload("Infos"). // Ensure related data is loaded
		Find(&orders).Error

	return orders, total, err
}
