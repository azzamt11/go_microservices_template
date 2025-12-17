package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// --- Context Keys and Handler Definitions ---

// contextKey is used to define a type for context keys to avoid collisions.
type contextKey string

const UserRoleContextKey contextKey = "userRole"

type AuthHandler struct {
	AuthRepo repository.AuthRepository
}

func NewAuthHandler(authRepo repository.AuthRepository) *AuthHandler {
	return &AuthHandler{AuthRepo: authRepo}
}

var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

// --- Helpers ---

func hashPassword(pw string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(bytes), err
}

func checkPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

func generateToken(user *model.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":  user.ID.String(),
		"name": user.Name,
		"role": user.Role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// writeJSONResponse is a helper to standardize JSON responses. <--- UNCOMMENTED!
/*func writeJSONResponse(w http.ResponseWriter, status int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := map[string]interface{}{
		"status":  status,
		"message": message,
		"data":    data,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}*/

// --- Routes (Handlers) ---

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONResponse(w, 400, nil, "Invalid payload")
		return
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		writeJSONResponse(w, 400, nil, "Username, email, and password are required")
		return
	}

	if _, err := h.AuthRepo.GetUserByEmail(req.Email); err == nil {
		writeJSONResponse(w, 409, nil, "Email already registered")
		return
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		writeJSONResponse(w, 500, nil, "Failed to hash password")
		return
	}

	const defaultRole model.Role = "USER"

	user := model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         defaultRole,
	}

	if err := h.AuthRepo.CreateUser(&user); err != nil {
		writeJSONResponse(w, 500, nil, "Registration failed: "+err.Error())
		return
	}

	writeJSONResponse(w, 201, nil, "Registration success")
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONResponse(w, 400, nil, "Invalid payload")
		return
	}

	user, err := h.AuthRepo.GetUserByEmail(req.Email)
	if err != nil || !checkPassword(user.PasswordHash, req.Password) {
		writeJSONResponse(w, 401, nil, "Invalid email or password")
		return
	}

	token, _ := generateToken(user)

	resp := map[string]interface{}{
		"token": token,
		"user":  user,
	}

	writeJSONResponse(w, 200, resp, "Login success")
}

// PromoteUserRequest defines the structure of the request payload
type PromoteUserRequest struct {
	UserID  string     `json:"user_id"`
	NewRole model.Role `json:"new_role"`
}

// PromoteUser handles the logic for promoting a user's role.
func (h *AuthHandler) PromoteUser(w http.ResponseWriter, r *http.Request) {
	var req PromoteUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONResponse(w, 400, nil, "Invalid payload")
		return
	}

	if req.UserID == "" || req.NewRole == "" {
		writeJSONResponse(w, 400, nil, "User ID and new role are required")
		return
	}

	targetID, err := uuid.Parse(req.UserID)
	if err != nil {
		writeJSONResponse(w, 400, nil, "Invalid user ID format")
		return
	}

	if req.NewRole != model.RoleAdmin && req.NewRole != model.RoleSuperAdmin {
		writeJSONResponse(w, 400, nil, "Invalid role. Can only promote to ADMIN or SUPERADMIN.")
		return
	}

	_, err = h.AuthRepo.GetUserByID(targetID)
	if err != nil {
		writeJSONResponse(w, 404, nil, "User not found.")
		return
	}

	err = h.AuthRepo.UpdateUserRole(targetID, req.NewRole)
	if err != nil {
		writeJSONResponse(w, 500, nil, "Failed to update user role: "+err.Error())
		return
	}

	writeJSONResponse(w, 200, map[string]string{"user_id": req.UserID, "new_role": string(req.NewRole)}, "User role updated successfully")
}

// UserResponse is a struct to define the structure of the data returned to the client,
// excluding sensitive fields like PasswordHash.
type UserResponse struct {
	ID    uuid.UUID  `json:"id"`
	Name  string     `json:"name"`
	Email string     `json:"email"`
	Role  model.Role `json:"role"`
}

// GetAllUsers handles fetching all registered users with pagination.
func (h *AuthHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {

	// --- 1. Get Pagination Parameters from Query String ---
	query := r.URL.Query()

	// Default values
	page := 1
	pageSize := 10

	// Extract 'page' parameter
	if pStr := query.Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
			page = p
		}
	}

	// Extract 'pageSize' parameter
	if psStr := query.Get("pageSize"); psStr != "" {
		if ps, err := strconv.Atoi(psStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	// --- 2. Call the new paginated repository function ---
	users, totalCount, err := h.AuthRepo.GetAllUsersPaginated(page, pageSize)
	if err != nil {
		// Log the error for internal debugging
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to retrieve user list.")
		return
	}

	// --- 3. Map to Response DTO (UserResponse) ---
	// Note: We use the local type name UserResponse here, but it must be defined in your response package or accessible here.
	userResponses := make([]model.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = model.UserResponse{
			ID:             user.ID,
			Name:           user.Name,
			Email:          user.Email,
			Role:           user.Role,
			Phone:          user.Phone,          // Included from model.User
			ProfilePicture: user.ProfilePicture, // Included from model.User
			CreatedAt:      user.CreatedAt,      // Included from model.User
		}
	}

	// --- 4. Construct Paginated Response ---
	response := model.PaginatedUserResponse{
		Date:       time.Now(),
		Count:      len(userResponses), // Number of items on the current page
		Page:       page,
		PageSize:   pageSize, // 👈 Added PageSize for client clarity
		TotalCount: totalCount,
		Items:      userResponses,
	}

	writeJSONResponse(w, http.StatusOK, response, "User list retrieved successfully")
}

// --- Middlewares ---
// (All middleware functions remain the same)
func AuthMiddleware(next http.Handler) http.Handler {
	// ... (implementation remains the same)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			writeJSONResponse(w, 401, nil, "Unauthorized")
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			writeJSONResponse(w, 401, nil, "Invalid token")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			writeJSONResponse(w, 401, nil, "Invalid token claims")
			return
		}

		role, ok := claims["role"].(string)
		if !ok {
			writeJSONResponse(w, 401, nil, "Role not found in token claims")
			return
		}

		// Add the role to the request context
		ctx := context.WithValue(r.Context(), UserRoleContextKey, role)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

func RoleCheckMiddleware(requiredRoles []model.Role, next http.Handler) http.Handler {
	// ... (implementation remains the same)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get the role from the request context
		roleValue := r.Context().Value(UserRoleContextKey)
		if roleValue == nil {
			writeJSONResponse(w, 403, nil, "Access forbidden: Authentication role not found.")
			return
		}

		userRole, ok := roleValue.(string)
		if !ok {
			writeJSONResponse(w, 500, nil, "Internal error: Failed to retrieve user role.")
			return
		}

		// Check if the user's role is in the list of required roles
		isAuthorized := false
		for _, required := range requiredRoles {
			if userRole == string(required) {
				isAuthorized = true
				break
			}
		}

		if !isAuthorized {
			writeJSONResponse(w, 403, nil, "Access forbidden: Insufficient role.")
			return
		}

		next.ServeHTTP(w, r)
	})
}
