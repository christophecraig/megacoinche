package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/christophecraig/megacoinche/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect to test database")
	}

	// Run auto migration for all models
	err = db.AutoMigrate(
		&models.User{},
		&models.UserStats{},
		&models.GameSession{},
		&models.Game{},
		&models.GamePlayer{},
		&models.Round{},
		&models.Trick{},
		&models.GameChat{},
		&models.GameHistory{},
		&models.GameHistoryPlayer{},
	)
	if err != nil {
		panic("failed to migrate test database")
	}
	
	return db
}

func TestRegisterUserDatabaseIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Set up test database
	db := setupTestDB()
	InitializeUserService(db)

	// Test case 1: Valid registration request
	t.Run("Valid registration creates user in DB", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/register", RegisterUser)

		reqBody := models.RegisterRequest{
			Email:    "test@example.com",
			Username: "testuser",
			Password: "password123",
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		
		var response models.RegisterResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "test@example.com", response.Email)
		assert.Equal(t, "testuser", response.Username)
		assert.Equal(t, "User registered successfully", response.Message)
		assert.NotZero(t, response.ID)
		
		// Verify the user was created in the database
		var user models.User
		result := db.First(&user, response.ID)
		assert.NoError(t, result.Error)
		assert.Equal(t, "test@example.com", user.Email)
		assert.Equal(t, "testuser", user.Username)
		assert.NotEqual(t, "password123", user.Password) // Should be hashed
	})

	// Test case 2: Duplicate email/username
	t.Run("Duplicate email returns conflict", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/register", RegisterUser)

		// First registration
		reqBody1 := models.RegisterRequest{
			Email:    "duplicate@example.com",
			Username: "dupuser",
			Password: "password123",
		}
		
		jsonBody1, _ := json.Marshal(reqBody1)
		req1, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBody1))
		req1.Header.Set("Content-Type", "application/json")

		w1 := httptest.NewRecorder()
		router.ServeHTTP(w1, req1)
		assert.Equal(t, http.StatusCreated, w1.Code)

		// Second registration with same email
		reqBody2 := models.RegisterRequest{
			Email:    "duplicate@example.com", // Same email
			Username: "anotheruser",
			Password: "password123",
		}
		
		jsonBody2, _ := json.Marshal(reqBody2)
		req2, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBody2))
		req2.Header.Set("Content-Type", "application/json")

		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)

		assert.Equal(t, http.StatusConflict, w2.Code)
	})
}

func TestLoginUserDatabaseIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Set up test database
	db := setupTestDB()
	InitializeUserService(db)

	// First, create a user to log in with
	user := &models.User{
		Email:    "login@example.com",
		Username: "loginuser",
		Password: "password123",
	}
	err := userService.CreateUser(user)
	assert.NoError(t, err)

	// Test case 1: Valid login request
	t.Run("Valid login with correct credentials", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/login", LoginUser)

		reqBody := models.LoginRequest{
			Email:    "login@example.com",
			Password: "password123",
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response models.LoginResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "login@example.com", response.Email)
		assert.Equal(t, "loginuser", response.Username)
		assert.Equal(t, "Login successful", response.Message)
		assert.NotEmpty(t, response.Token)
		assert.Equal(t, user.ID, response.UserID)
	})

	// Test case 2: Invalid credentials
	t.Run("Invalid credentials returns unauthorized", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/login", LoginUser)

		reqBody := models.LoginRequest{
			Email:    "login@example.com",
			Password: "wrongpassword", // Wrong password
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// Test case 3: User not found
	t.Run("Login for non-existent user returns unauthorized", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/login", LoginUser)

		reqBody := models.LoginRequest{
			Email:    "nonexistent@example.com",
			Password: "password123",
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

