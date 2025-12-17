package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/model"
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	AuthRepo repository.AuthRepository
}

func NewAuthHandler(authRepo repository.AuthRepository) *AuthHandler {
	return &AuthHandler{AuthRepo: authRepo}
}

var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

// Helpers -----------------------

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

// Routes ------------------------

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string     `json:"name"`
		Email    string     `json:"email"`
		Password string     `json:"password"`
		Role     model.Role `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONResponse(w, 400, nil, "Invalid payload")
		return
	}

	hash, _ := hashPassword(req.Password)

	user := model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         req.Role,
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

// Middleware --------------------

func AuthMiddleware(next http.Handler) http.Handler {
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

		next.ServeHTTP(w, r)
	})
}
