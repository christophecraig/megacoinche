package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateJWT(t *testing.T) {
	userID := uint(1)
	username := "testuser"
	email := "test@example.com"

	tokenString, err := GenerateJWT(userID, username, email)
	assert.NoError(t, err)
	assert.NotEmpty(t, tokenString)

	// Validate the generated token
	claims, err := ValidateJWT(tokenString)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, username, claims.Username)
	assert.Equal(t, email, claims.Email)
	assert.NotEmpty(t, claims.IssuedAt)
	assert.NotEmpty(t, claims.ExpiresAt)
}

func TestValidateJWT(t *testing.T) {
	userID := uint(1)
	username := "testuser"
	email := "test@example.com"

	// Generate a valid token
	validToken, err := GenerateJWT(userID, username, email)
	assert.NoError(t, err)

	// Test with valid token
	claims, err := ValidateJWT(validToken)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, username, claims.Username)
	assert.Equal(t, email, claims.Email)

	// Test with invalid token
	_, err = ValidateJWT("invalid-token-string")
	assert.Error(t, err)
}

func TestJWTWithDifferentData(t *testing.T) {
	// Test with different user data
	userID := uint(123)
	username := "anotheruser"
	email := "another@example.com"

	tokenString, err := GenerateJWT(userID, username, email)
	assert.NoError(t, err)
	assert.NotEmpty(t, tokenString)

	claims, err := ValidateJWT(tokenString)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, username, claims.Username)
	assert.Equal(t, email, claims.Email)
}

func TestJWTExpiration(t *testing.T) {
	userID := uint(1)
	username := "testuser"
	email := "test@example.com"

	tokenString, err := GenerateJWT(userID, username, email)
	assert.NoError(t, err)

	claims, err := ValidateJWT(tokenString)
	assert.NoError(t, err)
	
	// Check that token expires in the future
	assert.True(t, claims.ExpiresAt.After(time.Now()))
	
	// Check that token was issued recently
	assert.True(t, claims.IssuedAt.Before(time.Now()) || claims.IssuedAt.Equal(time.Now()))
}
