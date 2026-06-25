package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"ticket-system/middleware"
	"ticket-system/models"
	"ticket-system/repository"
	"ticket-system/utils"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// generateID creates a secure random hex ID of 16 bytes (32 characters).
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// RegisterHandler registers a new user in the system.
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	username := req.Username
	password := req.Password

	// Basic validation
	if username == "" || password == "" {
		utils.WriteError(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	id, err := generateID()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to generate ID")
		return
	}

	user := &models.User{
		ID:           id,
		Username:     username,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
	}

	err = repository.CreateUser(r.Context(), user)
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			utils.WriteError(w, http.StatusConflict, "Username already exists")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "Failed to register user")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, map[string]string{
		"message": "User registered successfully",
		"id":      user.ID,
	})
}

// LoginHandler authenticates a user and returns a JWT token.
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	username := req.Username
	password := req.Password

	if username == "" || password == "" {
		utils.WriteError(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	user, err := repository.GetUserByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			utils.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "Database error")
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		utils.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Generate JWT Token
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &middleware.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(middleware.GetJWTSecret())
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	utils.WriteJSON(w, http.StatusOK, models.LoginResponse{Token: tokenString})
}
