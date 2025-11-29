package models

import (
	"testing"
	"time"
	
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func TestUserHashPassword(t *testing.T) {
	user := &User{
		Email:    "test@example.com",
		Username: "testuser",
		Password: "password123",
	}

	err := user.HashPassword(user.Password)
	assert.NoError(t, err)
	assert.NotEqual(t, "password123", user.Password) // Password should be hashed
	
	// Check that the hashed password is valid
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("password123"))
	assert.NoError(t, err)
}

func TestUserCheckPassword(t *testing.T) {
	user := &User{
		Email:    "test@example.com",
		Username: "testuser",
		Password: "password123",
	}

	// Hash the password first
	err := user.HashPassword(user.Password)
	assert.NoError(t, err)

	// Check correct password
	result := user.CheckPassword("password123")
	assert.True(t, result)

	// Check wrong password
	result = user.CheckPassword("wrongpassword")
	assert.False(t, result)
}

func TestUserBeforeCreate(t *testing.T) {
	// Create a new user
	user := &User{
		Email:    "test@example.com",
		Username: "testuser",
		Password: "password123",
	}

	// Check that password is not yet hashed
	assert.Equal(t, "password123", user.Password)

	// Call BeforeCreate hook
	err := user.BeforeCreate(nil) // Pass nil as db for testing
	assert.NoError(t, err)
	
	// Check that password is now hashed
	assert.NotEqual(t, "password123", user.Password)
}

func TestUserStructFields(t *testing.T) {
	user := &User{
		ID:        1,
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "password123",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	assert.Equal(t, uint(1), user.ID)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "testuser", user.Username)
	assert.Equal(t, "password123", user.Password) // Before hooks haven't run yet
	assert.NotZero(t, user.CreatedAt)
	assert.NotZero(t, user.UpdatedAt)
}

func TestUserStatsStruct(t *testing.T) {
	now := time.Now()
	userStats := &UserStats{
		ID:              1,
		UserID:          1,
		TotalGames:      10,
		TotalWins:       7,
		TotalLosses:     3,
		WinRate:         0.7,
		TotalBelote:     2,
		TotalCoinche:    1,
		TotalPoints:     1500,
		CurrentStreak:   3,
		BestStreak:      5,
		LastPlayed:      &now,
		UpdatedAt:       time.Now(),
	}

	assert.Equal(t, uint(1), userStats.ID)
	assert.Equal(t, uint(1), userStats.UserID)
	assert.Equal(t, 10, userStats.TotalGames)
	assert.Equal(t, 7, userStats.TotalWins)
	assert.Equal(t, 3, userStats.TotalLosses)
	assert.Equal(t, 0.7, userStats.WinRate)
	assert.Equal(t, 2, userStats.TotalBelote)
	assert.Equal(t, 1, userStats.TotalCoinche)
	assert.Equal(t, 1500, userStats.TotalPoints)
	assert.Equal(t, 3, userStats.CurrentStreak)
	assert.Equal(t, 5, userStats.BestStreak)
	assert.NotNil(t, userStats.LastPlayed)
	assert.NotZero(t, userStats.UpdatedAt)
}
