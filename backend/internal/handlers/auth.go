// internal/handlers/auth.go

package handlers

import (
	"net/http"

	"github.com/christophecraig/megacoinche/backend/internal/database"
	"github.com/christophecraig/megacoinche/backend/internal/models"
	"github.com/christophecraig/megacoinche/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UserService handles data for user operations
var userService *database.UserService

// InitializeUserService initializes the user service with the database connection
func InitializeUserService(db *gorm.DB) {
	userService = database.NewUserService(db)
}

// RegisterUser handles user registration
func RegisterUser(c *gin.Context) {
	var req models.RegisterRequest
	
	// Bind JSON request to struct
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// Create a new user instance
	user := &models.User{
		Email:    req.Email,
		Username: req.Username,
		Password: req.Password, // Password will be hashed by BeforeCreate hook in model
	}
	
	// Attempt to create the user in the database
	err := userService.CreateUser(user)
	if err != nil {
		// Check if the error is due to duplicate email/username
		if err.Error() == "email or username already exists" {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Registration failed",
				"details": "Email or username already exists",
			})
			return
		}
		
		// For other errors
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to register user",
			"details": err.Error(),
		})
		return
	}
	
	// Return success response
	response := models.RegisterResponse{
		ID:       user.ID,
		Email:    user.Email,
		Username: user.Username,
		Message:  "User registered successfully",
	}
	
	c.JSON(http.StatusCreated, response)
}

// LoginUser handles user login
func LoginUser(c *gin.Context) {
	var req models.LoginRequest
	
	// Bind JSON request to struct
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// Retrieve user from database by email
	user, err := userService.GetUserByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
			"details": "User not found",
		})
		return
	}
	
	// Verify password
	if !user.CheckPassword(req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
			"details": "Incorrect password",
		})
		return
	}
	
	// Generate JWT token
	token, err := utils.GenerateJWT(user.ID, user.Username, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate token",
		})
		return
	}
	
	// Update last login time
	user.LastLogin = &user.UpdatedAt
	userService.UpdateUser(user) // Update last login in background
	
	response := models.LoginResponse{
		Token:    token,
		UserID:   user.ID,
		Email:    user.Email,
		Username: user.Username,
		Message:  "Login successful",
	}
	
	c.JSON(http.StatusOK, response)
}

