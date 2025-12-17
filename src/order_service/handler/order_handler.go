package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/model"
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/repository"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type contextKey string

const userIDContextKey contextKey = "userID"
const userRoleContextKey contextKey = "userRole"

// OrderHandler holds the repository dependencies
type OrderHandler struct {
	OrderRepo repository.OrderRepository
	InfoRepo  repository.InfoRepository
}

func GetUserIDFromContext(r *http.Request) (uuid.UUID, error) {
	// The value stored in context must be asserted to uuid.UUID type
	userID, ok := r.Context().Value(userIDContextKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, errors.New("user ID not found in context or invalid type")
	}
	// Check for zero UUID, which usually indicates an error during middleware processing
	if userID == uuid.Nil {
		return uuid.Nil, errors.New("user ID is empty")
	}
	return userID, nil
}

// NewOrderHandler creates a new handler instance
func NewOrderHandler(orderRepo repository.OrderRepository, bnkAccRepo repository.InfoRepository) *OrderHandler {
	return &OrderHandler{
		OrderRepo: orderRepo,
		InfoRepo:  bnkAccRepo,
	}
}

// Helper to write JSON response
func writeJSONResponse(w http.ResponseWriter, code int, data interface{}, message string) {
	w.Header().Set("Order-Type", "application/json")
	w.WriteHeader(code)

	// Use the comprehensive APIResponse structure
	response := model.APIResponse{
		Data:    data,
		Message: message,
		Code:    code,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"message": "Error encoding response"}`, http.StatusInternalServerError)
	}
}

// ----------------------------------------------------------------------
// --- 2. GET /order/all?page=X: Pagination Response (Ownership Enforced) ---
// Correctly uses GetUserIDFromContext and passes userID to the repository
func (h *OrderHandler) GetOrderAllPaginated(w http.ResponseWriter, r *http.Request) {
	// 1. Extract User ID from Context
	userID, err := GetUserIDFromContext(r)
	if err != nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "Unauthorized: Valid user token required")
		return
	}

	const limit = 10 // Items per page

	// Default to page 1
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	orders, _, err := h.OrderRepo.GetOrderAll(userID, page, limit) // <-- userID passed here
	if err != nil && err != gorm.ErrRecordNotFound {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to fetch orders")
		return
	}

	// Construct the paginated response body
	orderResponse := model.PaginatedOrderResponse{
		Date:  time.Now().UTC(),
		Count: len(orders),
		Page:  page,
		Items: orders,
	}

	paginatedResponse := model.PaginatedAPIResponse{
		Data:    orderResponse,
		Code:    http.StatusOK,
		Message: "success",
	}

	w.Header().Set("Order-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(paginatedResponse); err != nil {
		http.Error(w, `{"message": "Error encoding response"}`, http.StatusInternalServerError)
	}
}

// ----------------------------------------------------------------------
// --- 3. POST /order: Create Order (Ownership Stamp) ---
// Correctly uses GetUserIDFromContext and assigns userID to the new order
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// 1. Extract User ID from Context
	userID, err := GetUserIDFromContext(r)
	if err != nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "Unauthorized: Valid user token required")
		return
	}

	var order model.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// 2. ASSIGN USER ID
	order.UserID = userID // <-- UserID stamped here

	if err := h.OrderRepo.CreateOrder(r.Context(), &order); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create order")
		return
	}

	writeJSONResponse(w, http.StatusCreated, order, "Order successfully created")
}

// ----------------------------------------------------------------------
// --- 3B. POST /uploads/image: Upload Order Image ---
// (No change needed here)
func (h *OrderHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	// Limit request size (e.g., 10MB)
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10MB

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Missing file field")
		return
	}
	defer file.Close()

	// Ensure upload dir exists
	uploadDir := "/app/public/uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create upload directory")
		return
	}

	// Build filename: uuid + original ext (sanitized)
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".bin"
	}
	filename := uuid.New().String() + "-" + strconv.FormatInt(time.Now().Unix(), 10) + ext
	outPath := filepath.Join(uploadDir, filename)

	out, err := os.Create(outPath)
	if err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to save file")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to write file")
		return
	}

	// Return relative URL to file. Frontend will attempt to resolve relative -> absolute.
	urlPath := "/uploads/" + filename
	resp := map[string]string{"url": urlPath}
	writeJSONResponse(w, http.StatusCreated, resp, "upload successful")
}

// ----------------------------------------------------------------------
// --- 4. GET /order/detail/{id}: Get Order Detail (Ownership Enforced) ---
// Correctly uses GetUserIDFromContext and passes userID to the repository
func (h *OrderHandler) GetOrderDetail(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserIDFromContext(r)
	if err != nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "Unauthorized: Valid user token required")
		return
	}

	vars := mux.Vars(r)
	id := vars["id"]

	order, err := h.OrderRepo.GetOrderByID(id, userID) // <-- userID passed here
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Returns 404 if the order is not found OR if it doesn't belong to the user
			writeJSONResponse(w, http.StatusNotFound, nil, "Order not found or access denied")
			return
		}
		log.Printf("Failed to retrieve order ID %s: %v", id, err)
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to retrieve order data")
		return
	}

	writeJSONResponse(w, http.StatusOK, order, "success")
}

// ----------------------------------------------------------------------
// --- 5. PUT /order/detail/{id}: Update Order (Ownership Enforced) ---

func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	// 1. Extract User ID from Context
	userID, err := GetUserIDFromContext(r)
	if err != nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "Unauthorized: Valid user token required")
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]

	// The order ID is stored as a gorm.Model ID (uint)
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid order ID format. Must be a valid integer.")
		return
	}

	var updatedOrder model.Order
	if err := json.NewDecoder(r.Body).Decode(&updatedOrder); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// Ensure the ID from the URL is the one used for the update
	updatedOrder.ID = uint(id)

	// 2. Pass the authenticated UserID to the repository
	if err := h.OrderRepo.UpdateOrder(&updatedOrder, userID); err != nil { // <-- userID passed here
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Returns 404 if the order is not found OR if it doesn't belong to the user
			writeJSONResponse(w, http.StatusNotFound, nil, "Order not found or access denied")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to update order")
		return
	}

	writeJSONResponse(w, http.StatusOK, updatedOrder, "Order successfully updated")
}

// ----------------------------------------------------------------------
// --- 6. DELETE /order/detail/{id}: Delete Order (Ownership Enforced) ---

func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	// 1. Extract User ID from Context
	userID, err := GetUserIDFromContext(r)
	if err != nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "Unauthorized: Valid user token required")
		return
	}

	vars := mux.Vars(r)
	id := vars["id"] // ID is passed as string to the repo

	// Validation check for ID type
	if _, err := strconv.ParseUint(id, 10, 64); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid order ID format. Must be a valid integer.")
		return
	}

	// 2. Pass the authenticated UserID to the repository
	if err := h.OrderRepo.DeleteOrder(id, userID); err != nil { // <-- userID passed here
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Returns 404 if the order is not found OR if it doesn't belong to the user
			writeJSONResponse(w, http.StatusNotFound, nil, "Order not found or access denied")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to delete order")
		return
	}

	writeJSONResponse(w, http.StatusOK, nil, "Order successfully deleted")
}

// ----------------------------------------------------------------------
// --- Bank Account/Info Handlers (No changes as Order ownership logic is not applicable) ---
// Note: If you wanted to enforce ownership on these, you would need a UserID field on the Info model.

func (h *OrderHandler) CreateInfoHandler(w http.ResponseWriter, r *http.Request) {
	var info model.Info
	if err := json.NewDecoder(r.Body).Decode(&info); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	info.ID = uuid.New()

	if err := h.InfoRepo.CreateInfo(&info); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create bank account")
		return
	}

	writeJSONResponse(w, http.StatusCreated, info, "Bank account successfully created")
}

func (h *OrderHandler) GetAllInfosHandler(w http.ResponseWriter, r *http.Request) {
	infos, err := h.InfoRepo.GetAllInfos()

	if err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to retrieve bank accounts")
		return
	}

	writeJSONResponse(w, http.StatusOK, infos, "Successfully retrieved all bank accounts")
}

func (h *OrderHandler) GetInfoDetailHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid bank account ID format. Must be a valid UUID.")
		return
	}

	info, err := h.InfoRepo.GetInfoByID(id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSONResponse(w, http.StatusNotFound, nil, "Bank account not found")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to retrieve bank account")
		return
	}

	writeJSONResponse(w, http.StatusOK, info, "success")
}

func (h *OrderHandler) UpdateInfoHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid bank account ID format. Must be a valid UUID.")
		return
	}

	var updatedInfo model.Info
	if err := json.NewDecoder(r.Body).Decode(&updatedInfo); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	updatedInfo.ID = id

	// Assuming UpdateInfo only takes the ID and the data
	if err := h.InfoRepo.UpdateInfo(id, &updatedInfo); err != nil {
		// Check for gorm.ErrRecordNotFound explicitly for robustness
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSONResponse(w, http.StatusNotFound, nil, "Info not found for update")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to update info")
		return
	}

	writeJSONResponse(w, http.StatusOK, updatedInfo, "Info successfully updated")
}

func (h *OrderHandler) DeleteInfoHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid bank account ID format. Must be a valid UUID.")
		return
	}

	if err := h.InfoRepo.DeleteInfo(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSONResponse(w, http.StatusNotFound, nil, "Bank account not found for deletion")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to delete bank account")
		return
	}

	writeJSONResponse(w, http.StatusOK, nil, "Bank account successfully deleted")
}

func AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Get role from context
		role, ok := r.Context().Value(userRoleContextKey).(string)
		if !ok || role == "" {
			writeJSONResponse(w, http.StatusForbidden, nil, "Forbidden: User role not defined")
			return
		}

		// 2. Check for admin role
		if role != "admin" {
			log.Printf("Access denied: Role %s is not 'admin'", role)
			writeJSONResponse(w, http.StatusForbidden, nil, "Forbidden: Administrator access required")
			return
		}

		// 3. Admin check passed, call the next handler in the chain
		next.ServeHTTP(w, r)
	})
}

func (h *OrderHandler) GetOrderAllPaginatedAdmin(w http.ResponseWriter, r *http.Request) {
	// This handler is protected by AuthMiddleware and AdminMiddleware.

	// Parse pagination query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1 // Default to page 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10 // Default limit
	}

	// Call the new repository function to get ALL orders (unfiltered by user)
	// NOTE: You must update your OrderRepo interface and implementation first.
	orders, total, err := h.OrderRepo.GetAllOrdersPaginated(page, limit)
	if err != nil {
		log.Printf("Error fetching all orders for admin: %v", err)
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to fetch all orders")
		return
	}

	// Prepare the paginated response structure
	orderResponse := model.PaginatedOrderResponse{
		Date:  time.Now().UTC(),
		Count: int(total),
		Page:  page,
		Items: orders,
	}

	paginatedResponse := model.PaginatedAPIResponse{
		Data:    orderResponse,
		Code:    http.StatusOK,
		Message: "success",
	}

	w.Header().Set("Order-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(paginatedResponse); err != nil {
		http.Error(w, `{"message": "Error encoding response"}`, http.StatusInternalServerError)
	}
}
