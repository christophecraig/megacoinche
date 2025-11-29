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
)

func TestRegisterUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Set up test database with unique data for this test
	db := setupTestDB()
	InitializeUserService(db)

	// Test case 1: Valid registration request
	t.Run("Valid registration", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/register", RegisterUser)

		reqBody := models.RegisterRequest{
			Email:    "testregister@example.com",  // Unique email for this test
			Username: "testuserregister",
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
		assert.Equal(t, "testregister@example.com", response.Email)
		assert.Equal(t, "testuserregister", response.Username)
		assert.Equal(t, "User registered successfully", response.Message)
	})

	// Test case 2: Invalid email format
	t.Run("Invalid email format", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/register", RegisterUser)

		reqBody := models.RegisterRequest{
			Email:    "invalid-email",
			Username: "testuser",
			Password: "password123",
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	// Test case 3: Short password
	t.Run("Short password", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/register", RegisterUser)

		reqBody := models.RegisterRequest{
			Email:    "shortpassword@example.com",
			Username: "testuser",
			Password: "123", // Too short
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	// Test case 4: Missing required fields
	t.Run("Missing required fields", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/register", RegisterUser)

		// Empty JSON body
		req, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestLoginUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Set up test database with unique data for this test
	db := setupTestDB()
	InitializeUserService(db)

	// First, create a user to log in with for valid login test
	user := &models.User{
		Email:    "testlogin@example.com",  // Unique email for this test
		Username: "testuserlogin",
		Password: "password123",
	}
	_ = userService.CreateUser(user)

	// Test case 1: Valid login request
	t.Run("Valid login", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/login", LoginUser)

		reqBody := models.LoginRequest{
			Email:    "testlogin@example.com",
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
		assert.Equal(t, "testlogin@example.com", response.Email)
		assert.Equal(t, "testuserlogin", response.Username)
		assert.Equal(t, "Login successful", response.Message)
		assert.NotEmpty(t, response.Token)
	})

	// Test case 2: Invalid email format
	t.Run("Invalid email format", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/login", LoginUser)

		reqBody := models.LoginRequest{
			Email:    "invalid-email",
			Password: "password123",
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	// Test case 3: Missing password
	t.Run("Missing password", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/login", LoginUser)

		reqBody := models.LoginRequest{
			Email: "test@example.com",
			// Password field missing
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	// Test case 4: Missing required fields
	t.Run("Missing required fields", func(t *testing.T) {
		router := gin.Default()
		router.POST("/auth/login", LoginUser)

		// Empty JSON body
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
